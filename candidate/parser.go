package candidate

import "strings"

// Parse parses a class string into a Candidate. It returns ok=false when the
// class cannot be parsed into a known utility/variant combination.
func Parse(raw string, r Resolver) (Candidate, bool) {
	c := Candidate{Raw: raw}

	// Split into variant segments + base utility on top-level ':'.
	segments := splitTopLevel(raw, ':')
	if len(segments) == 0 {
		return c, false
	}
	base := segments[len(segments)-1]
	variantSegs := segments[:len(segments)-1]

	// Parse variants innermost-first (reverse of source order).
	for i := len(variantSegs) - 1; i >= 0; i-- {
		v, ok := parseVariant(variantSegs[i], r)
		if !ok {
			return c, false
		}
		c.Variants = append(c.Variants, v)
	}

	// Important may be a leading or trailing '!'.
	if strings.HasPrefix(base, "!") {
		c.Important = true
		base = base[1:]
	}
	if strings.HasSuffix(base, "!") {
		c.Important = true
		base = base[:len(base)-1]
	}
	if base == "" {
		return c, false
	}

	// Arbitrary property: [prop:value].
	if strings.HasPrefix(base, "[") && strings.HasSuffix(base, "]") {
		inner := base[1 : len(base)-1]
		prop, val, ok := splitFirst(inner, ':')
		if !ok || prop == "" {
			return c, false
		}
		c.Kind = Arbitrary
		c.Property = prop
		c.ArbValue = val
		return c, true
	}

	// Negative prefix.
	if strings.HasPrefix(base, "-") {
		c.Negative = true
		base = base[1:]
	}

	// Strip a trailing modifier ("/..."), unless it is part of an arbitrary
	// value group. We split off the modifier from the end first.
	utilPart, mod := splitModifier(base)
	c.Modifier = mod

	// Static utility (exact match) — only when no modifier and not negative.
	if !c.Negative && c.Modifier == nil && r.IsStaticUtility(utilPart) {
		c.Kind = Static
		c.Root = utilPart
		return c, true
	}

	// Functional utility: find the longest registered root.
	root, rest, ok := findFunctionalRoot(utilPart, r)
	if !ok {
		return c, false
	}
	c.Kind = Functional
	c.Root = root
	c.Value = parseValue(rest)
	// Fraction reconstruction: "w-1/2" splits into value "1" + modifier "2";
	// when both are numeric, re-join as a fraction value and drop the modifier.
	if c.Modifier != nil && c.Modifier.Kind == NamedModifier &&
		c.Value != nil && c.Value.Kind == NamedValue &&
		isNumeric(c.Value.Value) && isNumeric(c.Modifier.Value) {
		c.Value.Value = c.Value.Value + "/" + c.Modifier.Value
		c.Value.Fraction = c.Value.Value
		c.Modifier = nil
	}
	return c, true
}

// findFunctionalRoot finds the longest prefix of s (split on '-') that is a
// registered functional utility root. rest is the remainder used as the value.
func findFunctionalRoot(s string, r Resolver) (root, rest string, ok bool) {
	// Try the whole string as a bare functional root (value empty), e.g. "border".
	if r.IsFunctionalUtility(s) {
		return s, "", true
	}
	idx := -1
	for i := 0; i < len(s); i++ {
		if s[i] != '-' {
			continue
		}
		candidateRoot := s[:i]
		if r.IsFunctionalUtility(candidateRoot) {
			idx = i // keep going to find the longest match
		}
	}
	if idx == -1 {
		return "", "", false
	}
	return s[:idx], s[idx+1:], true
}

// parseValue classifies the value portion of a functional candidate.
func parseValue(s string) *Value {
	if s == "" {
		return nil
	}
	// Arbitrary value [..] possibly with a type hint "type:value".
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		inner := s[1 : len(s)-1]
		v := &Value{Kind: ArbitraryValue, Value: inner}
		if dt, rest, ok := splitFirst(inner, ':'); ok && isDataType(dt) {
			v.DataType = dt
			v.Value = rest
		}
		return v
	}
	// Fraction such as "1/2" (kept as named value; '/' here is not a modifier
	// because splitModifier only treats trailing /mod after the util).
	v := &Value{Kind: NamedValue, Value: s}
	if a, b, ok := splitFirst(s, '/'); ok && isNumeric(a) && isNumeric(b) {
		v.Fraction = s
	}
	return v
}

// splitModifier splits a trailing "/modifier" off the utility part. Fraction
// reconstruction (e.g. "w-1/2") is handled by the caller after the root is
// known, since only then can value vs. modifier be told apart.
func splitModifier(s string) (string, *Modifier) {
	// Find last top-level '/'.
	depth := 0
	slash := -1
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '[', '(':
			depth++
		case ']', ')':
			depth--
		case '/':
			if depth == 0 {
				slash = i
			}
		}
	}
	if slash == -1 {
		return s, nil
	}
	left := s[:slash]
	right := s[slash+1:]
	if right == "" {
		return left, nil
	}
	if strings.HasPrefix(right, "[") && strings.HasSuffix(right, "]") {
		return left, &Modifier{Kind: ArbitraryModifier, Value: right[1 : len(right)-1]}
	}
	return left, &Modifier{Kind: NamedModifier, Value: right}
}

// parseVariant parses a single variant segment.
func parseVariant(s string, r Resolver) (Variant, bool) {
	// Arbitrary variant: [selector] or [@media ...].
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		inner := s[1 : len(s)-1]
		return Variant{
			Kind:     ArbitraryVariant,
			Selector: inner,
			Relative: strings.Contains(inner, "&"),
		}, true
	}

	// Optional trailing modifier on the variant (e.g. group-hover/name).
	core, mod := splitModifier(s)

	// Static variant (exact).
	if mod == nil && r.IsStaticVariant(core) {
		return Variant{Kind: StaticVariant, Root: core}, true
	}

	// Compound variant: root '-' rest, where root is a compound variant.
	if root, rest, ok := splitFirst(core, '-'); ok && r.IsCompoundVariant(root) {
		// Arbitrary inner selector: group-[&:hover].
		if strings.HasPrefix(rest, "[") && strings.HasSuffix(rest, "]") {
			inner := rest[1 : len(rest)-1]
			return Variant{
				Kind:     CompoundVariant,
				Root:     root,
				Modifier: mod,
				Variant: &Variant{
					Kind:     ArbitraryVariant,
					Selector: inner,
					Relative: strings.Contains(inner, "&"),
				},
			}, true
		}
		inner, ok := parseVariant(rest, r)
		if !ok {
			return Variant{}, false
		}
		return Variant{Kind: CompoundVariant, Root: root, Modifier: mod, Variant: &inner}, true
	}

	// Functional variant: root '-' value (root registered as functional).
	if root, rest, ok := splitFirst(core, '-'); ok && r.IsFunctionalVariant(root) {
		val := parseValue(rest)
		return Variant{Kind: FunctionalVariant, Root: root, Value: val, Modifier: mod}, true
	}
	// Bare functional variant (e.g. "supports" with bracket handled above).
	if r.IsFunctionalVariant(core) {
		return Variant{Kind: FunctionalVariant, Root: core, Modifier: mod}, true
	}

	return Variant{}, false
}

// --- small string helpers (bracket/paren aware) ---

// splitTopLevel splits s on sep, ignoring sep inside [] and ().
func splitTopLevel(s string, sep byte) []string {
	var out []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '[', '(':
			depth++
		case ']', ')':
			depth--
		case sep:
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, s[start:])
	return out
}

// splitFirst splits s on the first top-level occurrence of sep.
func splitFirst(s string, sep byte) (left, right string, ok bool) {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '[', '(':
			depth++
		case ']', ')':
			depth--
		default:
			if s[i] == sep && depth == 0 {
				return s[:i], s[i+1:], true
			}
		}
	}
	return s, "", false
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

// isDataType reports whether a leading bracket segment is a known type hint.
func isDataType(s string) bool {
	switch s {
	case "length", "color", "angle", "number", "percentage", "url",
		"position", "image", "family-name", "string", "integer", "ratio":
		return true
	}
	return false
}
