package theme

import (
	_ "embed"

	"github.com/alexisbchz/tailwindgo/css"
)

//go:embed data/theme.css
var defaultThemeCSS string

// Default returns a theme populated from the embedded default theme.css. All
// entries are flagged Default so user @theme blocks can override them.
func Default() *Theme {
	t := New()
	if err := t.LoadCSS(defaultThemeCSS, FromDefault); err != nil {
		// The embedded file is known-good; a parse error is a programming bug.
		panic("theme: failed to parse embedded default theme: " + err.Error())
	}
	return t
}

// LoadCSS parses one or more @theme blocks (or a :root block) and adds every
// custom property declaration to the theme with the given base options. The
// per-block flags `inline` / `reference` in the @theme prelude are honored.
func (t *Theme) LoadCSS(input string, base Options) error {
	ast, err := css.Parse(input)
	if err != nil {
		return err
	}
	for _, n := range ast.Nodes {
		switch node := n.(type) {
		case *css.AtRule:
			if node.Name != "theme" {
				continue
			}
			opts := base | optionsFromParams(node.Params)
			t.addDecls(node.Nodes, opts)
		case *css.StyleRule:
			// Allow a :root { --x: ... } form too.
			t.addDecls(node.Nodes, base)
		}
	}
	return nil
}

func (t *Theme) addDecls(nodes []css.Node, opts Options) {
	for _, n := range nodes {
		d, ok := n.(*css.Declaration)
		if !ok {
			continue
		}
		if len(d.Property) >= 2 && d.Property[0] == '-' && d.Property[1] == '-' {
			t.Add(d.Property, d.Value, opts)
		}
	}
}

func optionsFromParams(params string) Options {
	var o Options
	for _, f := range fields(params) {
		switch f {
		case "inline":
			o |= Inline
		case "reference":
			o |= Reference
		}
	}
	return o
}

// fields splits on whitespace (small local helper to avoid importing strings).
func fields(s string) []string {
	var out []string
	start := -1
	for i := 0; i < len(s); i++ {
		c := s[i]
		ws := c == ' ' || c == '\t' || c == '\n' || c == '\r'
		if ws {
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
		} else if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, s[start:])
	}
	return out
}
