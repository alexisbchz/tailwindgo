package utilities

import (
	"strings"

	"github.com/alexisbchz/tailwindgo/candidate"
	"github.com/alexisbchz/tailwindgo/css"
	"github.com/alexisbchz/tailwindgo/theme"
)

// RegisterBuiltins populates a registry with the built-in utilities.
func RegisterBuiltins(r *Registry) {
	registerStatics(r)
	registerSpacing(r)
	registerSizing(r)
	registerColors(r)
	registerTypography(r)
	registerBordersEffects(r)
	registerLayout(r)
}

func registerStatics(r *Registry) {
	statics := map[string][]string{
		// display
		"block":        {"display", "block"},
		"inline-block": {"display", "inline-block"},
		"inline":       {"display", "inline"},
		"flex":         {"display", "flex"},
		"inline-flex":  {"display", "inline-flex"},
		"grid":         {"display", "grid"},
		"inline-grid":  {"display", "inline-grid"},
		"hidden":       {"display", "none"},
		"table":        {"display", "table"},
		"contents":     {"display", "contents"},
		"flow-root":    {"display", "flow-root"},
		// position
		"static":   {"position", "static"},
		"fixed":    {"position", "fixed"},
		"absolute": {"position", "absolute"},
		"relative": {"position", "relative"},
		"sticky":   {"position", "sticky"},
		// box-sizing
		"box-border":  {"box-sizing", "border-box"},
		"box-content": {"box-sizing", "content-box"},
		// flex direction / wrap
		"flex-row":          {"flex-direction", "row"},
		"flex-row-reverse":  {"flex-direction", "row-reverse"},
		"flex-col":          {"flex-direction", "column"},
		"flex-col-reverse":  {"flex-direction", "column-reverse"},
		"flex-wrap":         {"flex-wrap", "wrap"},
		"flex-wrap-reverse": {"flex-wrap", "wrap-reverse"},
		"flex-nowrap":       {"flex-wrap", "nowrap"},
		// align / justify
		"items-start":     {"align-items", "flex-start"},
		"items-end":       {"align-items", "flex-end"},
		"items-center":    {"align-items", "center"},
		"items-baseline":  {"align-items", "baseline"},
		"items-stretch":   {"align-items", "stretch"},
		"justify-start":   {"justify-content", "flex-start"},
		"justify-end":     {"justify-content", "flex-end"},
		"justify-center":  {"justify-content", "center"},
		"justify-between": {"justify-content", "space-between"},
		"justify-around":  {"justify-content", "space-around"},
		"justify-evenly":  {"justify-content", "space-evenly"},
		// text align
		"text-left":    {"text-align", "left"},
		"text-center":  {"text-align", "center"},
		"text-right":   {"text-align", "right"},
		"text-justify": {"text-align", "justify"},
		// font style / decoration / transform
		"italic":       {"font-style", "italic"},
		"not-italic":   {"font-style", "normal"},
		"underline":    {"text-decoration-line", "underline"},
		"overline":     {"text-decoration-line", "overline"},
		"line-through": {"text-decoration-line", "line-through"},
		"no-underline": {"text-decoration-line", "none"},
		"uppercase":    {"text-transform", "uppercase"},
		"lowercase":    {"text-transform", "lowercase"},
		"capitalize":   {"text-transform", "capitalize"},
		"normal-case":  {"text-transform", "none"},
		"antialiased":  {"-webkit-font-smoothing", "antialiased"},
		// overflow / visibility
		"overflow-auto":    {"overflow", "auto"},
		"overflow-hidden":  {"overflow", "hidden"},
		"overflow-visible": {"overflow", "visible"},
		"overflow-scroll":  {"overflow", "scroll"},
		"visible":          {"visibility", "visible"},
		"invisible":        {"visibility", "hidden"},
		"collapse":         {"visibility", "collapse"},
		// misc
		"grow":   {"flex-grow", "1"},
		"shrink": {"flex-shrink", "1"},
	}
	for name, pairs := range statics {
		r.AddStatic(name, staticDecls(pairs...))
	}
	// truncate is multi-declaration.
	r.AddStatic("truncate", staticDecls(
		"overflow", "hidden",
		"text-overflow", "ellipsis",
		"white-space", "nowrap",
	))
}

func registerSpacing(r *Registry) {
	spacing := map[string][]string{
		"p":       {"padding"},
		"px":      {"padding-inline"},
		"py":      {"padding-block"},
		"pt":      {"padding-top"},
		"pr":      {"padding-right"},
		"pb":      {"padding-bottom"},
		"pl":      {"padding-left"},
		"m":       {"margin"},
		"mx":      {"margin-inline"},
		"my":      {"margin-block"},
		"mt":      {"margin-top"},
		"mr":      {"margin-right"},
		"mb":      {"margin-bottom"},
		"ml":      {"margin-left"},
		"gap":     {"gap"},
		"gap-x":   {"column-gap"},
		"gap-y":   {"row-gap"},
		"inset":   {"inset"},
		"inset-x": {"inset-inline"},
		"inset-y": {"inset-block"},
		"top":     {"top"},
		"right":   {"right"},
		"bottom":  {"bottom"},
		"left":    {"left"},
	}
	for root, props := range spacing {
		props := props
		r.AddFunctional(root, func(c candidate.Candidate, t *theme.Theme) []css.Node {
			v, ok := spacingValue(c, t)
			if !ok {
				return nil
			}
			out := make([]css.Node, 0, len(props))
			for _, p := range props {
				out = append(out, css.Decl(p, v))
			}
			return out
		})
	}
}

func registerSizing(r *Registry) {
	sizing := map[string]string{
		"w":     "width",
		"h":     "height",
		"size":  "", // handled specially below
		"min-w": "min-width",
		"min-h": "min-height",
		"max-w": "max-width",
		"max-h": "max-height",
	}
	for root, prop := range sizing {
		prop := prop
		root := root
		r.AddFunctional(root, func(c candidate.Candidate, t *theme.Theme) []css.Node {
			v, ok := sizeValue(c, t, prop)
			if !ok {
				return nil
			}
			if root == "size" {
				return []css.Node{css.Decl("width", v), css.Decl("height", v)}
			}
			return []css.Node{css.Decl(prop, v)}
		})
	}
}

// sizeValue resolves width/height: keywords, fractions, --spacing scale,
// --container scale (for max-w), or arbitrary.
func sizeValue(c candidate.Candidate, t *theme.Theme, prop string) (string, bool) {
	if c.Value == nil {
		return "", false
	}
	if c.Value.Kind == candidate.ArbitraryValue {
		return c.Value.Value, true
	}
	switch c.Value.Value {
	case "full":
		return "100%", true
	case "screen":
		if strings.Contains(prop, "height") {
			return "100vh", true
		}
		return "100vw", true
	case "min":
		return "min-content", true
	case "max":
		return "max-content", true
	case "fit":
		return "fit-content", true
	case "auto":
		return "auto", true
	case "px":
		return "1px", true
	}
	if p, ok := fractionToPercent(c); ok {
		return p, true
	}
	if isNumeric(c.Value.Value) {
		return "calc(var(--spacing) * " + c.Value.Value + ")", true
	}
	// container scale (e.g. max-w-md)
	if _, ok := t.Resolve("--container", c.Value.Value); ok {
		return "var(--container-" + c.Value.Value + ")", true
	}
	return "", false
}

func registerColors(r *Registry) {
	colors := map[string]string{
		"bg":      "background-color",
		"text":    "color", // also font-size; handled in typography override
		"border":  "border-color",
		"fill":    "fill",
		"stroke":  "stroke",
		"ring":    "--tw-ring-color",
		"accent":  "accent-color",
		"caret":   "caret-color",
		"outline": "outline-color",
	}
	for root, prop := range colors {
		prop := prop
		// text and border are multi-purpose; handled elsewhere with fallthrough.
		if root == "text" || root == "border" {
			continue
		}
		r.AddFunctional(root, colorUtil(prop))
	}
}

func colorUtil(prop string) CompileFn {
	return func(c candidate.Candidate, t *theme.Theme) []css.Node {
		return colorWithAlpha(prop, c, t)
	}
}

func registerTypography(r *Registry) {
	// text: font-size (named theme key or arbitrary) OR color.
	r.AddFunctional("text", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if c.Value == nil {
			return nil
		}
		// Font size from --text namespace.
		if c.Value.Kind == candidate.NamedValue {
			if _, ok := t.Resolve("--text", c.Value.Value); ok {
				nodes := []css.Node{css.Decl("font-size", "var(--text-"+c.Value.Value+")")}
				if _, ok := t.Get("--text-" + c.Value.Value + "--line-height"); ok {
					nodes = append(nodes, css.Decl("line-height", "var(--tw-leading, var(--text-"+c.Value.Value+"--line-height))"))
				}
				return nodes
			}
		}
		// Arbitrary length-like value -> font-size; otherwise a color.
		if c.Value.Kind == candidate.ArbitraryValue && isLengthLike(c.Value.Value) {
			return []css.Node{css.Decl("font-size", c.Value.Value)}
		}
		if nodes := colorWithAlpha("color", c, t); nodes != nil {
			return nodes
		}
		return nil
	})

	// font: weight (named) or family (named).
	r.AddFunctional("font", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if c.Value == nil {
			return nil
		}
		if c.Value.Kind == candidate.NamedValue {
			if _, ok := t.Resolve("--font-weight", c.Value.Value); ok {
				v := "var(--font-weight-" + c.Value.Value + ")"
				return []css.Node{css.Decl("--tw-font-weight", v), css.Decl("font-weight", v)}
			}
			if _, ok := t.Resolve("--font", c.Value.Value); ok {
				return []css.Node{css.Decl("font-family", "var(--font-"+c.Value.Value+")")}
			}
		}
		return []css.Node{css.Decl("font-weight", c.Value.Value)}
	})

	r.AddFunctional("leading", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		var v string
		switch {
		case c.Value == nil:
			return nil
		case c.Value.Kind == candidate.ArbitraryValue:
			v = c.Value.Value
		case isNumeric(c.Value.Value):
			v = "calc(var(--spacing) * " + c.Value.Value + ")"
		default:
			if _, ok := t.Resolve("--leading", c.Value.Value); ok {
				v = "var(--leading-" + c.Value.Value + ")"
			} else {
				return nil
			}
		}
		return []css.Node{css.Decl("--tw-leading", v), css.Decl("line-height", v)}
	})

	r.AddFunctional("tracking", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if v, ok := themeValue(c, t, "--tracking"); ok {
			return []css.Node{css.Decl("--tw-tracking", v), css.Decl("letter-spacing", v)}
		}
		return nil
	})
}

func registerBordersEffects(r *Registry) {
	// rounded: border-radius from --radius namespace (bare -> var(--radius)).
	radiusSides := map[string][]string{
		"rounded":    {"border-radius"},
		"rounded-t":  {"border-top-left-radius", "border-top-right-radius"},
		"rounded-r":  {"border-top-right-radius", "border-bottom-right-radius"},
		"rounded-b":  {"border-bottom-right-radius", "border-bottom-left-radius"},
		"rounded-l":  {"border-top-left-radius", "border-bottom-left-radius"},
		"rounded-tl": {"border-top-left-radius"},
		"rounded-tr": {"border-top-right-radius"},
		"rounded-bl": {"border-bottom-left-radius"},
		"rounded-br": {"border-bottom-right-radius"},
	}
	for root, props := range radiusSides {
		props := props
		r.AddFunctional(root, func(c candidate.Candidate, t *theme.Theme) []css.Node {
			var v string
			if c.Value == nil {
				v = themeRef(t, "--radius", "")
			} else if c.Value.Kind == candidate.ArbitraryValue {
				v = c.Value.Value
			} else {
				switch c.Value.Value {
				case "none":
					v = "0"
				case "full":
					v = "calc(infinity * 1px)"
				default:
					if _, ok := t.Resolve("--radius", c.Value.Value); ok {
						v = themeRef(t, "--radius", c.Value.Value)
					} else {
						return nil
					}
				}
			}
			out := make([]css.Node, 0, len(props))
			for _, p := range props {
				out = append(out, css.Decl(p, v))
			}
			return out
		})
	}

	// Directional border widths/colors.
	borderSides := map[string]string{
		"border-t": "top", "border-r": "right", "border-b": "bottom", "border-l": "left",
		"border-x": "inline", "border-y": "block",
	}
	for root, side := range borderSides {
		side := side
		styleProp := "border-" + side + "-style"
		widthProp := "border-" + side + "-width"
		colorProp := "border-" + side + "-color"
		r.AddFunctional(root, func(c candidate.Candidate, t *theme.Theme) []css.Node {
			if c.Value == nil {
				return []css.Node{css.Decl(styleProp, "var(--tw-border-style)"), css.Decl(widthProp, "1px")}
			}
			if _, ok := colorValueIfColor(c, t); ok {
				return colorWithAlpha(colorProp, c, t)
			}
			if c.Value.Kind == candidate.ArbitraryValue {
				return []css.Node{css.Decl(styleProp, "var(--tw-border-style)"), css.Decl(widthProp, c.Value.Value)}
			}
			if isNumeric(c.Value.Value) {
				return []css.Node{css.Decl(styleProp, "var(--tw-border-style)"), css.Decl(widthProp, c.Value.Value+"px")}
			}
			return nil
		})
	}

	// content-* (content-none).
	r.AddFunctional("content", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if c.Value != nil && c.Value.Value == "none" {
			return []css.Node{css.Decl("--tw-content", "none"), css.Decl("content", "none")}
		}
		if c.Value != nil && c.Value.Kind == candidate.ArbitraryValue {
			return []css.Node{css.Decl("--tw-content", c.Value.Value), css.Decl("content", "var(--tw-content)")}
		}
		return nil
	})

	// transition (shorthand utility).
	r.AddStatic("transition", staticDecls(
		"transition-property", transitionProperties,
		"transition-timing-function", "var(--tw-ease, var(--default-transition-timing-function))",
		"transition-duration", "var(--tw-duration, var(--default-transition-duration))",
	))

	// border: width (bare/number/arbitrary) or color.
	r.AddFunctional("border", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if c.Value == nil {
			return []css.Node{css.Decl("border-style", "var(--tw-border-style)"), css.Decl("border-width", "1px")}
		}
		if _, ok := colorValueIfColor(c, t); ok {
			return colorWithAlpha("border-color", c, t)
		}
		if c.Value.Kind == candidate.ArbitraryValue {
			return []css.Node{css.Decl("border-style", "var(--tw-border-style)"), css.Decl("border-width", c.Value.Value)}
		}
		if isNumeric(c.Value.Value) {
			return []css.Node{css.Decl("border-style", "var(--tw-border-style)"), css.Decl("border-width", c.Value.Value+"px")}
		}
		return nil
	})

	r.AddFunctional("opacity", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if c.Value == nil {
			return nil
		}
		if c.Value.Kind == candidate.ArbitraryValue {
			return []css.Node{css.Decl("opacity", c.Value.Value)}
		}
		if isNumeric(c.Value.Value) {
			return []css.Node{css.Decl("opacity", c.Value.Value+"%")}
		}
		return nil
	})

	r.AddFunctional("shadow", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		var raw string
		if c.Value == nil {
			raw, _ = t.Get("--shadow")
		} else if c.Value.Kind == candidate.NamedValue {
			raw, _ = t.Resolve("--shadow", c.Value.Value)
		} else {
			raw = c.Value.Value
		}
		if raw == "" {
			return nil
		}
		return []css.Node{
			css.Decl("--tw-shadow", shadowColorize(raw)),
			css.Decl("box-shadow", shadowChain),
		}
	})
}

// transitionProperties is the property list emitted by the `transition` utility.
const transitionProperties = "color, background-color, border-color, outline-color, " +
	"text-decoration-color, fill, stroke, --tw-gradient-from, --tw-gradient-via, " +
	"--tw-gradient-to, opacity, box-shadow, transform, translate, scale, rotate, filter, " +
	"-webkit-backdrop-filter, backdrop-filter, display, content-visibility, overlay, pointer-events"

// shadowChain is the fixed box-shadow composition Tailwind emits.
const shadowChain = "var(--tw-inset-shadow), var(--tw-inset-ring-shadow), " +
	"var(--tw-ring-offset-shadow), var(--tw-ring-shadow), var(--tw-shadow)"

// shadowColorize wraps each rgb(...) color in a shadow value with the
// --tw-shadow-color fallback, matching Tailwind's --tw-shadow output.
func shadowColorize(raw string) string {
	var b strings.Builder
	for {
		i := strings.Index(raw, "rgb(")
		if i < 0 {
			b.WriteString(raw)
			break
		}
		depth, j := 0, i
		for j < len(raw) {
			if raw[j] == '(' {
				depth++
			} else if raw[j] == ')' {
				depth--
				if depth == 0 {
					j++
					break
				}
			}
			j++
		}
		b.WriteString(raw[:i])
		b.WriteString("var(--tw-shadow-color, ")
		b.WriteString(raw[i:j])
		b.WriteString(")")
		raw = raw[j:]
	}
	return b.String()
}

// themeRef returns the inline value for Inline theme entries, else a var() ref.
func themeRef(t *theme.Theme, namespace, key string) string {
	name := namespace
	if key != "" {
		name = namespace + "-" + key
	}
	if e, ok := t.Entry(name); ok && e.Options&theme.Inline != 0 {
		return e.Value
	}
	return "var(" + name + ")"
}

// isLengthLike reports whether a value looks like a CSS length/size (so
// text-[13px] is a font-size, not a color).
func isLengthLike(v string) bool {
	if v == "" {
		return false
	}
	for _, unit := range []string{"px", "rem", "em", "vh", "vw", "ch", "%", "pt", "vmin", "vmax"} {
		if strings.HasSuffix(v, unit) {
			return true
		}
	}
	return isNumeric(v)
}

// colorValueIfColor returns a color only when the named value is a real color
// key (so border-2 is not misread as a color).
func colorValueIfColor(c candidate.Candidate, t *theme.Theme) (string, bool) {
	if c.Value == nil {
		return "", false
	}
	if c.Value.Kind == candidate.ArbitraryValue {
		return "", false // arbitrary on border is treated as width here
	}
	switch c.Value.Value {
	case "transparent", "current", "inherit":
		return colorValue(c, t)
	}
	if _, ok := t.Resolve("--color", c.Value.Value); ok {
		return colorValue(c, t)
	}
	return "", false
}

func registerLayout(r *Registry) {
	// z-index, order, flex-basis, grow/shrink with value, grid columns/rows.
	r.AddFunctional("z", bareNumeric("z-index"))
	r.AddFunctional("order", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if c.Value != nil && c.Value.Kind == candidate.NamedValue {
			switch c.Value.Value {
			case "first":
				return []css.Node{css.Decl("order", "-9999")}
			case "last":
				return []css.Node{css.Decl("order", "9999")}
			case "none":
				return []css.Node{css.Decl("order", "0")}
			}
		}
		return bareNumeric("order")(c, t)
	})
	r.AddFunctional("grow", bareNumeric("flex-grow"))
	r.AddFunctional("shrink", bareNumeric("flex-shrink"))
	r.AddFunctional("basis", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if v, ok := sizeValue(c, t, "flex-basis"); ok {
			return []css.Node{css.Decl("flex-basis", v)}
		}
		return nil
	})
	r.AddFunctional("grid-cols", gridTemplate("grid-template-columns"))
	r.AddFunctional("grid-rows", gridTemplate("grid-template-rows"))
	r.AddFunctional("col-span", func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if c.Value != nil && c.Value.Value == "full" {
			return []css.Node{css.Decl("grid-column", "1 / -1")}
		}
		if v, ok := bareValue(c); ok {
			return []css.Node{css.Decl("grid-column", "span "+v+" / span "+v)}
		}
		return nil
	})
}

func bareNumeric(prop string) CompileFn {
	return func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if c.Value == nil {
			return nil
		}
		if c.Value.Kind == candidate.ArbitraryValue {
			return []css.Node{css.Decl(prop, c.Value.Value)}
		}
		if isNumeric(c.Value.Value) {
			return []css.Node{css.Decl(prop, signed(c.Value.Value, c.Negative))}
		}
		if c.Value.Value == "auto" {
			return []css.Node{css.Decl(prop, "auto")}
		}
		return nil
	}
}

func gridTemplate(prop string) CompileFn {
	return func(c candidate.Candidate, t *theme.Theme) []css.Node {
		if c.Value == nil {
			return nil
		}
		if c.Value.Kind == candidate.ArbitraryValue {
			return []css.Node{css.Decl(prop, c.Value.Value)}
		}
		if c.Value.Value == "none" {
			return []css.Node{css.Decl(prop, "none")}
		}
		if isNumeric(c.Value.Value) {
			return []css.Node{css.Decl(prop, "repeat("+c.Value.Value+", minmax(0, 1fr))")}
		}
		return nil
	}
}
