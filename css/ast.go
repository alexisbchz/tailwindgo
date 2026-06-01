// Package css provides a dependency-free CSS tokenizer, AST, parser and printer.
//
// It is usable entirely on its own: Parse turns a CSS string into an AST, and
// each Node can serialize itself back to CSS via WriteTo. The AST mirrors the
// node kinds used by the Tailwind engine: style rules, at-rules, declarations
// and comments, plus internal Context/AtRoot wrappers used during compilation.
package css

import (
	"io"
	"strings"
)

// Span records a byte range [Start, End) in the original source.
type Span struct {
	Start int
	End   int
}

// Node is any element of the CSS AST.
type Node interface {
	// WriteTo serializes the node (and its children) as CSS.
	WriteTo(w io.Writer, opt PrintOptions, depth int) (int64, error)
	// span returns the node's source span (zero value if synthetic).
	span() Span
}

// Declaration is a `property: value` pair, optionally `!important`.
type Declaration struct {
	Property  string
	Value     string
	Important bool
	Sp        Span
}

func (d *Declaration) span() Span { return d.Sp }

// StyleRule is a selector with a block of child nodes, e.g. `.foo { ... }`.
type StyleRule struct {
	Selector string
	Nodes    []Node
	Sp       Span
}

func (r *StyleRule) span() Span { return r.Sp }

// AtRule is an at-rule such as `@media (...) { ... }` or `@import "...";`.
// When Nodes is nil the at-rule is a statement terminated by `;`.
type AtRule struct {
	Name   string // without the leading '@', e.g. "media"
	Params string
	Nodes  []Node
	Block  bool // true if it has a { } block (even if empty)
	Sp     Span
}

func (a *AtRule) span() Span { return a.Sp }

// Comment is a `/* ... */` comment.
type Comment struct {
	Text string
	Sp   Span
}

func (c *Comment) span() Span { return c.Sp }

// Context is an internal wrapper carrying key/value context down the tree
// without emitting anything itself. It is flattened by Optimize.
type Context struct {
	Values map[string]string
	Nodes  []Node
}

func (c *Context) span() Span { return Span{} }

// AtRoot is an internal wrapper hoisting its children to the top level.
// It is flattened by Optimize.
type AtRoot struct {
	Nodes []Node
}

func (a *AtRoot) span() Span { return Span{} }

// AST is the root of a parsed stylesheet.
type AST struct {
	Nodes []Node
}

// String serializes the AST to formatted CSS.
func (a *AST) String() string {
	var b strings.Builder
	_, _ = a.WriteTo(&b, DefaultPrintOptions(), 0)
	return b.String()
}

// WriteTo serializes all root nodes.
func (a *AST) WriteTo(w io.Writer, opt PrintOptions, _ int) (int64, error) {
	var total int64
	for _, n := range a.Nodes {
		c, err := n.WriteTo(w, opt, 0)
		total += c
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

// Helpers to construct nodes succinctly (handy in utilities/variants).

// Decl builds a Declaration.
func Decl(property, value string) *Declaration {
	return &Declaration{Property: property, Value: value}
}

// Rule builds a StyleRule.
func Rule(selector string, nodes ...Node) *StyleRule {
	return &StyleRule{Selector: selector, Nodes: nodes}
}

// At builds a block at-rule.
func At(name, params string, nodes ...Node) *AtRule {
	return &AtRule{Name: name, Params: params, Nodes: nodes, Block: true}
}

// AtStmt builds a statement at-rule (terminated by ';').
func AtStmt(name, params string) *AtRule {
	return &AtRule{Name: name, Params: params, Block: false}
}

// Walk visits node and all descendants in document order. If fn returns false
// the walk does not descend into that node's children.
func Walk(nodes []Node, fn func(Node) bool) {
	for _, n := range nodes {
		if !fn(n) {
			continue
		}
		switch t := n.(type) {
		case *StyleRule:
			Walk(t.Nodes, fn)
		case *AtRule:
			Walk(t.Nodes, fn)
		case *Context:
			Walk(t.Nodes, fn)
		case *AtRoot:
			Walk(t.Nodes, fn)
		}
	}
}

// Clone returns a deep copy of a node.
func Clone(n Node) Node {
	switch t := n.(type) {
	case *Declaration:
		c := *t
		return &c
	case *Comment:
		c := *t
		return &c
	case *StyleRule:
		return &StyleRule{Selector: t.Selector, Nodes: cloneAll(t.Nodes), Sp: t.Sp}
	case *AtRule:
		return &AtRule{Name: t.Name, Params: t.Params, Nodes: cloneAll(t.Nodes), Block: t.Block, Sp: t.Sp}
	case *Context:
		return &Context{Values: t.Values, Nodes: cloneAll(t.Nodes)}
	case *AtRoot:
		return &AtRoot{Nodes: cloneAll(t.Nodes)}
	}
	return n
}

func cloneAll(nodes []Node) []Node {
	out := make([]Node, len(nodes))
	for i, n := range nodes {
		out[i] = Clone(n)
	}
	return out
}

// Optimize flattens Context and AtRoot wrappers, producing a clean tree.
// AtRoot children are hoisted to the top level (appended after other nodes).
func Optimize(nodes []Node) []Node {
	var out, hoisted []Node
	for _, n := range nodes {
		switch t := n.(type) {
		case *Context:
			out = append(out, Optimize(t.Nodes)...)
		case *AtRoot:
			hoisted = append(hoisted, Optimize(t.Nodes)...)
		case *StyleRule:
			t.Nodes = Optimize(t.Nodes)
			out = append(out, t)
		case *AtRule:
			t.Nodes = Optimize(t.Nodes)
			out = append(out, t)
		default:
			out = append(out, n)
		}
	}
	return append(out, hoisted...)
}
