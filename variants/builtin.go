package variants

import (
	"strings"

	"github.com/alexisbchz/tailwindgo/candidate"
	"github.com/alexisbchz/tailwindgo/css"
	"github.com/alexisbchz/tailwindgo/theme"
)

// RegisterBuiltins populates a registry with built-in variants. Registration
// order defines sort/apply order, mirroring Tailwind's grouping.
func RegisterBuiltins(r *Registry) {
	// Pseudo-class variants -> "&:<sel>".
	pseudoSelector := map[string]string{
		"first": "first-child", "last": "last-child", "only": "only-child",
		"odd": "nth-child(odd)", "even": "nth-child(even)",
	}
	pseudo := []string{
		"focus", "focus-within", "focus-visible", "active", "visited",
		"target", "disabled", "enabled", "checked", "required", "valid", "invalid",
		"first", "last", "only", "odd", "even", "empty", "default", "indeterminate",
	}
	for _, name := range pseudo {
		sel := name
		if s, ok := pseudoSelector[name]; ok {
			sel = s
		}
		s := "&:" + sel
		r.AddStatic(name, func(content []css.Node, _ candidate.Variant, _ *theme.Theme) ([]css.Node, bool) {
			return ampRule(s, content), true
		})
	}

	// hover gets a "(hover: hover)" media guard inside "&:hover".
	r.AddStatic("hover", func(content []css.Node, _ candidate.Variant, _ *theme.Theme) ([]css.Node, bool) {
		return ampRule("&:hover", atWrap("media", "(hover: hover)", content)), true
	})

	// Pseudo-element variants.
	elements := map[string]string{
		"placeholder": "::placeholder", "selection": "::selection",
		"first-line": "::first-line", "first-letter": "::first-letter",
		"marker": "::marker", "backdrop": "::backdrop",
	}
	for name, el := range elements {
		el := el
		r.AddStatic(name, func(content []css.Node, _ candidate.Variant, _ *theme.Theme) ([]css.Node, bool) {
			return ampRule("&"+el, content), true
		})
	}
	// before/after prepend `content: var(--tw-content)`.
	for _, name := range []string{"before", "after"} {
		el := "&::" + name
		r.AddStatic(name, func(content []css.Node, _ candidate.Variant, _ *theme.Theme) ([]css.Node, bool) {
			body := append([]css.Node{css.Decl("content", "var(--tw-content)")}, content...)
			return ampRule(el, body), true
		})
	}

	// Media variants.
	r.AddStatic("dark", mediaWrap("(prefers-color-scheme: dark)"))
	r.AddStatic("motion-safe", mediaWrap("(prefers-reduced-motion: no-preference)"))
	r.AddStatic("motion-reduce", mediaWrap("(prefers-reduced-motion: reduce)"))
	r.AddStatic("print", mediaWrap("print"))

	// Functional min/max breakpoint variants.
	r.AddFunctional("min", func(content []css.Node, v candidate.Variant, t *theme.Theme) ([]css.Node, bool) {
		w, ok := breakpointWidth(v, t)
		if !ok {
			return nil, false
		}
		return atWrap("media", "(min-width: "+w+")", content), true
	})
	r.AddFunctional("max", func(content []css.Node, v candidate.Variant, t *theme.Theme) ([]css.Node, bool) {
		w, ok := breakpointWidth(v, t)
		if !ok {
			return nil, false
		}
		return atWrap("media", "(width < "+w+")", content), true
	})

	// aria / data functional variants.
	r.AddFunctional("aria", attrVariant("aria-"))
	r.AddFunctional("data", attrVariant("data-"))
	r.AddFunctional("supports", func(content []css.Node, v candidate.Variant, _ *theme.Theme) ([]css.Node, bool) {
		if v.Value == nil {
			return nil, false
		}
		cond := v.Value.Value
		if !strings.Contains(cond, ":") {
			cond = cond + ": var(--tw)"
		}
		return atWrap("supports", "("+cond+")", content), true
	})

	// Compound variants.
	r.AddCompound("group", compoundWith(".group", " *"))
	r.AddCompound("peer", compoundWith(".peer", " ~ *"))
	r.AddCompound("has", func(content []css.Node, v candidate.Variant, _ *theme.Theme) ([]css.Node, bool) {
		sel := hasSelector(v.Variant)
		if sel == "" {
			return nil, false
		}
		return ampRule("&:has("+sel+")", content), true
	})
	r.AddCompound("not", func(content []css.Node, v candidate.Variant, _ *theme.Theme) ([]css.Node, bool) {
		sel := notSelector(v.Variant)
		if sel == "" {
			return nil, false
		}
		return ampRule("&:not("+sel+")", content), true
	})
}

// RegisterBreakpoints adds sm/md/lg/... static variants from the theme's
// --breakpoint-* namespace as min-width media queries.
func RegisterBreakpoints(r *Registry, t *theme.Theme) {
	for _, kv := range t.Namespace("--breakpoint") {
		r.AddStatic(kv.Key, mediaWrap("(min-width: "+kv.Value+")"))
	}
}

func mediaWrap(query string) ApplyFn {
	return func(content []css.Node, _ candidate.Variant, _ *theme.Theme) ([]css.Node, bool) {
		return atWrap("media", query, content), true
	}
}

func attrVariant(prefix string) ApplyFn {
	return func(content []css.Node, v candidate.Variant, _ *theme.Theme) ([]css.Node, bool) {
		if v.Value == nil {
			return nil, false
		}
		val := v.Value.Value
		if v.Value.Kind == candidate.ArbitraryValue {
			return ampRule("&["+prefix+quoteAttrValue(val)+"]", content), true
		}
		return ampRule("&["+prefix+val+"=\"true\"]", content), true
	}
}

// quoteAttrValue normalizes "key=value" -> `key="value"` (Tailwind quotes the
// right-hand side of arbitrary attribute selectors).
func quoteAttrValue(s string) string {
	i := strings.IndexByte(s, '=')
	if i < 0 {
		return s
	}
	key, val := s[:i], s[i+1:]
	if strings.HasPrefix(val, `"`) || strings.HasPrefix(val, `'`) {
		return s
	}
	return key + `="` + val + `"`
}

// compoundWith builds group/peer compounds: "&:is(:where(.group)<inner> *)".
func compoundWith(marker, tail string) ApplyFn {
	return func(content []css.Node, v candidate.Variant, _ *theme.Theme) ([]css.Node, bool) {
		if v.Variant == nil {
			return nil, false
		}
		inner := innerSelector(v.Variant)
		sel := "&:is(:where(" + marker + ")" + inner + tail + ")"
		// A hovered group/peer keeps the (hover: hover) media guard.
		if v.Variant.Kind == candidate.StaticVariant && v.Variant.Root == "hover" {
			return ampRule(sel, atWrap("media", "(hover: hover)", content)), true
		}
		return ampRule(sel, content), true
	}
}

func pseudoName(name string) string {
	switch name {
	case "first":
		return "first-child"
	case "last":
		return "last-child"
	case "odd":
		return "nth-child(odd)"
	case "even":
		return "nth-child(even)"
	}
	return name
}

// innerSelector renders a compound's inner variant as a selector fragment.
func innerSelector(v *candidate.Variant) string {
	if v == nil {
		return ""
	}
	switch v.Kind {
	case candidate.ArbitraryVariant:
		return strings.ReplaceAll(v.Selector, "&", "")
	case candidate.StaticVariant:
		return ":" + pseudoName(v.Root)
	}
	return ""
}

// hasSelector renders the inner selector for has-*, matching Tailwind's
// "*:is(:focus)" wrapping for pseudo selectors.
func hasSelector(v *candidate.Variant) string {
	if v == nil {
		return ""
	}
	switch v.Kind {
	case candidate.ArbitraryVariant:
		sel := v.Selector
		if strings.HasPrefix(sel, ":") {
			return "*:is(" + sel + ")"
		}
		return strings.ReplaceAll(sel, "&", "")
	case candidate.StaticVariant:
		return "*:is(:" + pseudoName(v.Root) + ")"
	}
	return ""
}

// notSelector renders the inner selector for not-*, prepending '*' to pseudos
// (e.g. not-first -> ":not(*:first-child)").
func notSelector(v *candidate.Variant) string {
	if v == nil {
		return ""
	}
	switch v.Kind {
	case candidate.ArbitraryVariant:
		return strings.ReplaceAll(v.Selector, "&", "")
	case candidate.StaticVariant:
		return "*:" + pseudoName(v.Root)
	}
	return ""
}

func breakpointWidth(v candidate.Variant, t *theme.Theme) (string, bool) {
	if v.Value == nil {
		return "", false
	}
	if v.Value.Kind == candidate.ArbitraryValue {
		return v.Value.Value, true
	}
	return t.Resolve("--breakpoint", v.Value.Value)
}
