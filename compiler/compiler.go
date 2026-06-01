// Package compiler orchestrates the Tailwind compilation pipeline: it parses an
// input stylesheet, processes @theme/@apply/@tailwind at-rules, compiles the
// registered candidates into sorted CSS, and serializes the result.
package compiler

import (
	"fmt"
	"strings"

	"github.com/alexisbchz/tailwindgo/css"
	"github.com/alexisbchz/tailwindgo/design"
	"github.com/alexisbchz/tailwindgo/theme"
)

// Compiler holds a parsed input and accumulates candidates to compile.
type Compiler struct {
	ds    *design.System
	input *css.AST
	seen  map[string]bool
	order []string
}

// New parses the input CSS, merges any @theme blocks over the default theme,
// and returns a ready compiler.
func New(input string) (*Compiler, error) {
	ast, err := css.Parse(input)
	if err != nil {
		return nil, err
	}

	th := theme.Default()
	// Merge user @theme blocks (override defaults).
	for _, n := range ast.Nodes {
		if at, ok := n.(*css.AtRule); ok && at.Name == "theme" {
			if err := th.LoadCSS(serialize(at), 0); err != nil {
				return nil, fmt.Errorf("compiler: %w", err)
			}
		}
	}

	return &Compiler{
		ds:    design.NewWithTheme(th),
		input: ast,
		seen:  map[string]bool{},
	}, nil
}

// DesignSystem exposes the underlying design system (escape hatch for tooling).
func (c *Compiler) DesignSystem() *design.System { return c.ds }

// Add registers candidate classes to compile. Duplicate classes are ignored
// (unparsable ones are skipped at build time). Order of first appearance is
// remembered.
func (c *Compiler) Add(classes ...string) {
	for _, cl := range classes {
		if cl == "" || c.seen[cl] {
			continue
		}
		c.seen[cl] = true
		c.order = append(c.order, cl)
	}
}

// Build compiles everything and returns formatted CSS.
func (c *Compiler) Build() (string, error) {
	return c.BuildCSS(css.DefaultPrintOptions())
}

// BuildCSS compiles everything and serializes with the given print options.
func (c *Compiler) BuildCSS(opt css.PrintOptions) (string, error) {
	// Compile candidates.
	var items []compiled
	for _, class := range c.order {
		if item, ok := compileCandidate(c.ds, class); ok {
			items = append(items, item)
		}
	}
	sortCompiled(items)

	utilityNodes := make([]css.Node, 0, len(items))
	for _, it := range items {
		utilityNodes = append(utilityNodes, it.node)
	}

	// Determine which theme variables are referenced and build a :root block.
	rootBlock := c.usedThemeRoot(utilityNodes)

	// Assemble output by transforming the input AST.
	out, injected, err := c.transform(c.input.Nodes, rootBlock, utilityNodes)
	if err != nil {
		return "", err
	}
	if !injected {
		// No @tailwind marker present: append theme vars + utilities at the end.
		if rootBlock != nil {
			out = append(out, rootBlock)
		}
		out = append(out, utilityNodes...)
	}

	out = css.Optimize(out)
	var b strings.Builder
	for _, n := range out {
		if _, err := n.WriteTo(&b, opt, 0); err != nil {
			return "", err
		}
	}
	return b.String(), nil
}

// transform walks input nodes, dropping @theme, expanding @apply, and replacing
// the @tailwind utilities / @import "tailwindcss" marker with the root block and
// compiled utilities.
func (c *Compiler) transform(nodes []css.Node, rootBlock css.Node, utilities []css.Node) ([]css.Node, bool, error) {
	var out []css.Node
	injected := false
	for _, n := range nodes {
		switch node := n.(type) {
		case *css.AtRule:
			switch {
			case node.Name == "theme":
				// Merged into the theme already; drop from output.
				continue
			case isTailwindMarker(node):
				if rootBlock != nil {
					out = append(out, rootBlock)
				}
				out = append(out, utilities...)
				injected = true
			case node.Name == "apply":
				return nil, injected, fmt.Errorf("compiler: @apply must be used inside a rule")
			default:
				kids, _, err := c.transform(node.Nodes, nil, nil)
				if err != nil {
					return nil, injected, err
				}
				node.Nodes = kids
				out = append(out, node)
			}
		case *css.StyleRule:
			kids, err := c.expandApply(node.Nodes)
			if err != nil {
				return nil, injected, err
			}
			node.Nodes = kids
			out = append(out, node)
		default:
			out = append(out, n)
		}
	}
	return out, injected, nil
}

// expandApply replaces `@apply ...` statements inside a rule's body with the
// compiled declarations of the referenced utilities.
func (c *Compiler) expandApply(nodes []css.Node) ([]css.Node, error) {
	var out []css.Node
	for _, n := range nodes {
		at, ok := n.(*css.AtRule)
		if !ok || at.Name != "apply" {
			out = append(out, n)
			continue
		}
		for _, class := range strings.Fields(at.Params) {
			cand, ok := c.ds.Parse(class)
			if !ok {
				return nil, fmt.Errorf("compiler: @apply: unknown class %q", class)
			}
			if len(cand.Variants) > 0 {
				return nil, fmt.Errorf("compiler: @apply with variants (%q) is not supported", class)
			}
			decls, ok := c.ds.Utilities.Compile(cand, c.ds.Theme)
			if !ok {
				return nil, fmt.Errorf("compiler: @apply: cannot compile %q", class)
			}
			out = append(out, decls...)
		}
	}
	return out, nil
}

// usedThemeRoot builds a ":root" style rule declaring every theme variable that
// is referenced (transitively) by the compiled utilities. Returns nil if none.
func (c *Compiler) usedThemeRoot(nodes []css.Node) css.Node {
	used := map[string]bool{}
	var scan func(ns []css.Node)
	scan = func(ns []css.Node) {
		for _, n := range ns {
			switch t := n.(type) {
			case *css.Declaration:
				for _, name := range varsIn(t.Value) {
					c.markVar(name, used)
				}
			case *css.StyleRule:
				scan(t.Nodes)
			case *css.AtRule:
				scan(t.Nodes)
			}
		}
	}
	scan(nodes)
	if len(used) == 0 {
		return nil
	}
	// Emit in theme declaration order.
	root := &css.StyleRule{Selector: ":root, :host"}
	for _, key := range c.ds.Theme.Keys() {
		if used[key] {
			if v, ok := c.ds.Theme.Get(key); ok {
				root.Nodes = append(root.Nodes, css.Decl(key, v))
			}
		}
	}
	if len(root.Nodes) == 0 {
		return nil
	}
	return root
}

// markVar marks a theme variable and any variables it transitively references.
func (c *Compiler) markVar(name string, used map[string]bool) {
	if used[name] {
		return
	}
	val, ok := c.ds.Theme.Get(name)
	if !ok {
		return // not a theme var (e.g. --tw-* runtime var)
	}
	used[name] = true
	for _, ref := range varsIn(val) {
		c.markVar(ref, used)
	}
}

// varsIn extracts --custom-property names referenced via var() in a value.
func varsIn(value string) []string {
	var out []string
	i := 0
	for {
		idx := strings.Index(value[i:], "var(")
		if idx < 0 {
			break
		}
		j := i + idx + len("var(")
		// Read the variable name up to ',' or ')'.
		k := j
		for k < len(value) && value[k] != ',' && value[k] != ')' {
			k++
		}
		name := strings.TrimSpace(value[j:k])
		if strings.HasPrefix(name, "--") {
			out = append(out, name)
		}
		i = j
	}
	return out
}

func isTailwindMarker(at *css.AtRule) bool {
	if at.Name == "tailwind" {
		// @tailwind utilities / @tailwind base etc. Treat "utilities" as marker.
		return strings.HasPrefix(at.Params, "utilities") || at.Params == ""
	}
	if at.Name == "import" {
		p := strings.Trim(at.Params, `"' `)
		return p == "tailwindcss"
	}
	return false
}

func serialize(n css.Node) string {
	var b strings.Builder
	_, _ = n.WriteTo(&b, css.DefaultPrintOptions(), 0)
	return b.String()
}
