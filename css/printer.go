package css

import (
	"io"
	"strings"
)

// PrintOptions controls serialization.
type PrintOptions struct {
	Minify bool
	Indent string // used when not minifying
}

// DefaultPrintOptions returns pretty-printing options (2-space indent).
func DefaultPrintOptions() PrintOptions {
	return PrintOptions{Minify: false, Indent: "  "}
}

// MinifyOptions returns compact printing options.
func MinifyOptions() PrintOptions {
	return PrintOptions{Minify: true}
}

type counter struct {
	w   io.Writer
	n   int64
	err error
}

func (c *counter) write(s string) {
	if c.err != nil || s == "" {
		return
	}
	n, err := io.WriteString(c.w, s)
	c.n += int64(n)
	c.err = err
}

func indent(opt PrintOptions, depth int) string {
	if opt.Minify {
		return ""
	}
	return strings.Repeat(opt.Indent, depth)
}

func nl(opt PrintOptions) string {
	if opt.Minify {
		return ""
	}
	return "\n"
}

// WriteTo serializes a declaration.
func (d *Declaration) WriteTo(w io.Writer, opt PrintOptions, depth int) (int64, error) {
	c := &counter{w: w}
	c.write(indent(opt, depth))
	c.write(d.Property)
	if opt.Minify {
		c.write(":")
	} else {
		c.write(": ")
	}
	c.write(d.Value)
	if d.Important {
		if opt.Minify {
			c.write("!important")
		} else {
			c.write(" !important")
		}
	}
	// In minify mode the terminating ';' is emitted by writeChildren as a
	// separator, so the final declaration in a block omits it.
	if !opt.Minify {
		c.write(";")
		c.write(nl(opt))
	}
	return c.n, c.err
}

// needsTerminator reports whether a node must be followed by ';' when it is
// not the last sibling in minified output.
func needsTerminator(n Node) bool {
	// Statement at-rules emit their own ';'; only declarations rely on the
	// separator so the final one in a block can drop it.
	_, ok := n.(*Declaration)
	return ok
}

// WriteTo serializes a comment.
func (cm *Comment) WriteTo(w io.Writer, opt PrintOptions, depth int) (int64, error) {
	c := &counter{w: w}
	if opt.Minify {
		// Drop non-license comments when minifying.
		if !strings.HasPrefix(strings.TrimSpace(cm.Text), "!") {
			return 0, nil
		}
	}
	c.write(indent(opt, depth))
	c.write("/*")
	c.write(cm.Text)
	c.write("*/")
	c.write(nl(opt))
	return c.n, c.err
}

func writeChildren(c *counter, nodes []Node, opt PrintOptions, depth int) {
	for i, n := range nodes {
		cc, err := n.WriteTo(c.w, opt, depth)
		c.n += cc
		if err != nil {
			c.err = err
			return
		}
		// Minify: separate terminator-needing nodes with ';' (omit after last).
		if opt.Minify && needsTerminator(n) && i < len(nodes)-1 {
			c.write(";")
		}
	}
}

// WriteTo serializes a style rule and its block.
func (r *StyleRule) WriteTo(w io.Writer, opt PrintOptions, depth int) (int64, error) {
	c := &counter{w: w}
	c.write(indent(opt, depth))
	c.write(r.Selector)
	if opt.Minify {
		c.write("{")
	} else {
		c.write(" {\n")
	}
	writeChildren(c, r.Nodes, opt, depth+1)
	c.write(indent(opt, depth))
	c.write("}")
	c.write(nl(opt))
	return c.n, c.err
}

// WriteTo serializes an at-rule (block or statement form).
func (a *AtRule) WriteTo(w io.Writer, opt PrintOptions, depth int) (int64, error) {
	c := &counter{w: w}
	c.write(indent(opt, depth))
	c.write("@")
	c.write(a.Name)
	if a.Params != "" {
		c.write(" ")
		c.write(a.Params)
	}
	if !a.Block {
		c.write(";")
		c.write(nl(opt))
		return c.n, c.err
	}
	if opt.Minify {
		c.write("{")
	} else {
		c.write(" {\n")
	}
	writeChildren(c, a.Nodes, opt, depth+1)
	c.write(indent(opt, depth))
	c.write("}")
	c.write(nl(opt))
	return c.n, c.err
}

// WriteTo for Context just serializes children (no own output).
func (ctx *Context) WriteTo(w io.Writer, opt PrintOptions, depth int) (int64, error) {
	c := &counter{w: w}
	writeChildren(c, ctx.Nodes, opt, depth)
	return c.n, c.err
}

// WriteTo for AtRoot just serializes children inline.
func (a *AtRoot) WriteTo(w io.Writer, opt PrintOptions, depth int) (int64, error) {
	c := &counter{w: w}
	writeChildren(c, a.Nodes, opt, depth)
	return c.n, c.err
}
