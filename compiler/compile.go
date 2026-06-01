package compiler

import (
	"github.com/alexisbchz/tailwindgo/css"
	"github.com/alexisbchz/tailwindgo/design"
)

// compiled holds a compiled candidate plus its sort metadata.
type compiled struct {
	class       string
	node        css.Node
	variantSort int // sum of variant orders (media/responsive sort later)
	propIndex   int // index of the first declaration's property
	declCount   int
}

// compileCandidate compiles a single class into a CSS node (a style rule,
// possibly wrapped in at-rules by variants). ok=false if it is not a valid
// utility.
func compileCandidate(ds *design.System, class string) (compiled, bool) {
	c, ok := ds.Parse(class)
	if !ok {
		return compiled{}, false
	}
	nodes, ok := ds.Utilities.Compile(c, ds.Theme)
	if !ok || len(nodes) == 0 {
		return compiled{}, false
	}
	if c.Important {
		for _, n := range nodes {
			if d, ok := n.(*css.Declaration); ok {
				d.Important = true
			}
		}
	}

	// Apply variants innermost-first, nesting content with native CSS nesting.
	content := nodes
	variantSort := 0
	for _, v := range c.Variants {
		wrapped, ok := ds.Variants.Apply(content, v, ds.Theme)
		if !ok {
			return compiled{}, false
		}
		content = wrapped
		variantSort += ds.Variants.Order(v)
	}
	var node css.Node = &css.StyleRule{Selector: "." + css.EscapeClassName(class), Nodes: content}

	propIndex := 1 << 30
	if d, ok := nodes[0].(*css.Declaration); ok {
		propIndex = propertyOrder(d.Property)
	}

	return compiled{
		class:       class,
		node:        node,
		variantSort: variantSort,
		propIndex:   propIndex,
		declCount:   len(nodes),
	}, true
}
