// Package conformance canonicalizes CSS for semantic comparison between our
// engine and the reference Tailwind output. It flattens CSS nesting (resolving
// '&'), normalizes equivalent at-rule syntax, and drops the reference engine's
// defaults-injection noise (@property / @layer properties) so that comparisons
// reflect real differences in the compiled utilities.
package conformance

import (
	"regexp"
	"sort"
	"strings"

	"github.com/alexisbchz/tailwindgo/css"
)

// Leaf is a fully-resolved declaration with its at-rule context and selector.
type Leaf struct {
	Ctx  string // joined conditional at-rule context (sorted-stable)
	Sel  string
	Decl string
}

func (l Leaf) String() string { return l.Ctx + " ‖ " + l.Sel + " ‖ " + l.Decl }

// Canonicalize parses CSS and returns its leaves in document order.
func Canonicalize(cssText string) ([]Leaf, error) {
	ast, err := css.Parse(cssText)
	if err != nil {
		return nil, err
	}
	var leaves []Leaf
	flatten(ast.Nodes, nil, "", &leaves)
	return leaves, nil
}

func flatten(nodes []css.Node, ctx []string, sel string, out *[]Leaf) {
	for _, n := range nodes {
		switch t := n.(type) {
		case *css.Declaration:
			if t.Property == "" {
				continue
			}
			*out = append(*out, Leaf{
				Ctx:  strings.Join(ctx, " && "),
				Sel:  normSelector(sel),
				Decl: normDecl(t),
			})
		case *css.StyleRule:
			flatten(t.Nodes, ctx, combineSel(sel, t.Selector), out)
		case *css.AtRule:
			if dropAtRule(t) {
				continue
			}
			if isConditional(t.Name) {
				flatten(t.Nodes, append(cloneCtx(ctx), "@"+t.Name+" "+normParams(t.Name, t.Params)), sel, out)
			} else {
				// Transparent wrappers like @layer utilities: keep context.
				flatten(t.Nodes, ctx, sel, out)
			}
		}
	}
}

func cloneCtx(ctx []string) []string {
	c := make([]string, len(ctx))
	copy(c, ctx)
	return c
}

// combineSel resolves a nested selector against its parent.
func combineSel(parent, child string) string {
	child = strings.TrimSpace(child)
	if child == "" {
		return parent
	}
	if strings.Contains(child, "&") {
		if parent == "" {
			return strings.ReplaceAll(child, "&", "")
		}
		// Resolve each comma-separated part.
		parts := strings.Split(child, ",")
		for i, p := range parts {
			parts[i] = strings.ReplaceAll(strings.TrimSpace(p), "&", parent)
		}
		return strings.Join(parts, ", ")
	}
	if parent == "" {
		return child
	}
	return parent + " " + child
}

// dropAtRule removes reference-engine defaults-injection noise.
func dropAtRule(a *css.AtRule) bool {
	switch a.Name {
	case "property":
		return true
	case "layer":
		// Drop the properties layer (defaults), keep utilities/base passthrough.
		return strings.HasPrefix(strings.TrimSpace(a.Params), "properties")
	}
	return false
}

func isConditional(name string) bool {
	switch name {
	case "media", "supports", "container":
		return true
	}
	return false
}

var wsRun = regexp.MustCompile(`\s+`)

func normSelector(s string) string {
	s = wsRun.ReplaceAllString(s, " ")
	s = strings.ReplaceAll(s, " ,", ",")
	return strings.TrimSpace(s)
}

func normDecl(d *css.Declaration) string {
	v := wsRun.ReplaceAllString(d.Value, " ")
	v = strings.TrimSpace(v)
	out := strings.TrimSpace(d.Property) + ":" + v
	if d.Important {
		out += "!important"
	}
	return out
}

var (
	reMinWidth  = regexp.MustCompile(`width\s*>=\s*(\S+)`)
	reMaxWidth  = regexp.MustCompile(`width\s*<=\s*(\S+)`)
	reMaxWidthS = regexp.MustCompile(`width\s*<\s*(\S+)`)
)

// normParams canonicalizes at-rule params, mapping equivalent media range
// syntax to a single form so "width >= 48rem" == "min-width: 48rem".
func normParams(name, params string) string {
	p := wsRun.ReplaceAllString(params, " ")
	p = strings.TrimSpace(p)
	if name == "media" {
		p = reMinWidth.ReplaceAllString(p, "min-width: $1")
		p = reMaxWidth.ReplaceAllString(p, "max-width: $1")
		p = reMaxWidthS.ReplaceAllString(p, "max-width: $1")
		p = strings.ReplaceAll(p, " ", "")
	}
	return p
}

// Render produces a stable ordered string for diffing.
func Render(leaves []Leaf) string {
	var b strings.Builder
	for _, l := range leaves {
		b.WriteString(l.String())
		b.WriteByte('\n')
	}
	return b.String()
}

// RenderSorted produces an order-independent representation (for separating
// ordering differences from content differences).
func RenderSorted(leaves []Leaf) string {
	lines := make([]string, len(leaves))
	for i, l := range leaves {
		lines[i] = l.String()
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}
