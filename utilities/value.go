package utilities

import (
	"strconv"
	"strings"

	"github.com/alexisbchz/tailwindgo/candidate"
	"github.com/alexisbchz/tailwindgo/css"
	"github.com/alexisbchz/tailwindgo/theme"
)

// spacingValue resolves a spacing-scale value: arbitrary, "auto"/"px"/"full",
// or a numeric multiple of the --spacing base (preferring an exact
// --spacing-<n> theme key when present). Honors negative candidates.
func spacingValue(c candidate.Candidate, t *theme.Theme) (string, bool) {
	if c.Value == nil {
		return "", false
	}
	neg := c.Negative
	if c.Value.Kind == candidate.ArbitraryValue {
		return signed(c.Value.Value, neg), true
	}
	if c.Value.Fraction != "" {
		spaced := strings.Replace(c.Value.Fraction, "/", " / ", 1)
		return "calc(" + spaced + " * 100%)", true
	}
	v := c.Value.Value
	switch v {
	case "auto":
		return "auto", true
	case "full":
		return "100%", true
	case "px":
		return signed("1px", neg), true
	}
	// Exact theme key, e.g. --spacing-4.
	if val, ok := t.Resolve("--spacing", v); ok && val != "" {
		_ = val
		return signed("var(--spacing-"+v+")", neg), true
	}
	// Numeric multiple of the --spacing base.
	if isNumeric(v) {
		mult := v
		if neg {
			mult = "-" + v
		}
		return "calc(var(--spacing) * " + mult + ")", true
	}
	return "", false
}

// themeValue resolves a functional value against a single theme namespace,
// returning a var() reference for named keys or the raw arbitrary value.
func themeValue(c candidate.Candidate, t *theme.Theme, namespace string) (string, bool) {
	if c.Value == nil {
		return "", false
	}
	if c.Value.Kind == candidate.ArbitraryValue {
		return c.Value.Value, true
	}
	if _, ok := t.Resolve(namespace, c.Value.Value); ok {
		return "var(" + namespace + "-" + c.Value.Value + ")", true
	}
	return "", false
}

// bareValue returns the value as-is for named/arbitrary (e.g. z-10 -> "10").
func bareValue(c candidate.Candidate) (string, bool) {
	if c.Value == nil {
		return "", false
	}
	return signed(c.Value.Value, c.Negative), true
}

// fractionOrValue handles fraction values (-> percentage) else passes through.
func fractionToPercent(c candidate.Candidate) (string, bool) {
	if c.Value == nil {
		return "", false
	}
	if c.Value.Fraction != "" {
		// Tailwind emits the fraction with spaces around '/': "1 / 2".
		spaced := strings.Replace(c.Value.Fraction, "/", " / ", 1)
		return "calc(" + spaced + " * 100%)", true
	}
	return "", false
}

// colorValue resolves a color: theme color var(), arbitrary, or keyword.
func colorValue(c candidate.Candidate, t *theme.Theme) (string, bool) {
	if c.Value == nil {
		return "", false
	}
	if c.Value.Kind == candidate.ArbitraryValue {
		return c.Value.Value, true
	}
	switch c.Value.Value {
	case "transparent":
		return "transparent", true
	case "current":
		return "currentcolor", true
	case "inherit":
		return "inherit", true
	}
	if _, ok := t.Resolve("--color", c.Value.Value); ok {
		return "var(--color-" + c.Value.Value + ")", true
	}
	return "", false
}

// colorWithAlpha emits the declaration(s) for a color utility, including the
// opacity fallback when a modifier is present: an srgb color-mix using the
// resolved value, plus a nested @supports with the oklab/var form (matching
// Tailwind v4 output).
func colorWithAlpha(prop string, c candidate.Candidate, t *theme.Theme) []css.Node {
	ref, ok := colorValue(c, t)
	if !ok {
		return nil
	}
	if c.Modifier == nil {
		return []css.Node{css.Decl(prop, ref)}
	}
	alpha := modifierAlpha(*c.Modifier)
	if alpha == "100%" {
		return []css.Node{css.Decl(prop, ref)}
	}
	resolved := resolvedColor(c, t)
	srgb := "color-mix(in srgb, " + resolved + " " + alpha + ", transparent)"
	oklab := "color-mix(in oklab, " + ref + " " + alpha + ", transparent)"
	return []css.Node{
		css.Decl(prop, srgb),
		css.At("supports", "(color: color-mix(in lab, red, red))", css.Decl(prop, oklab)),
	}
}

// resolvedColor returns the concrete color value used for the srgb fallback.
func resolvedColor(c candidate.Candidate, t *theme.Theme) string {
	if c.Value == nil {
		return ""
	}
	if c.Value.Kind == candidate.ArbitraryValue {
		return c.Value.Value
	}
	if v, ok := t.Resolve("--color", c.Value.Value); ok {
		return v
	}
	switch c.Value.Value {
	case "transparent":
		return "transparent"
	case "current":
		return "currentcolor"
	case "inherit":
		return "inherit"
	}
	return ""
}

// modifierAlpha converts a modifier into a percentage alpha string.
func modifierAlpha(m candidate.Modifier) string {
	v := m.Value
	if strings.HasSuffix(v, "%") {
		return v
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil {
		if f <= 1 && strings.Contains(v, ".") {
			// 0.5 -> 50%
			return trimFloat(f*100) + "%"
		}
		return trimFloat(f) + "%"
	}
	return v + "%"
}

func trimFloat(f float64) string {
	s := strconv.FormatFloat(f, 'f', -1, 64)
	return s
}

func signed(v string, neg bool) string {
	if !neg {
		return v
	}
	if strings.HasPrefix(v, "-") {
		return v[1:]
	}
	return "-" + v
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	dot := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '.' && !dot {
			dot = true
			continue
		}
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}
