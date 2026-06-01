// Package candidate parses Tailwind class strings such as
// "hover:md:bg-red-500/50!" into structured Candidate values.
//
// The parser is decoupled from the utility/variant registries via the Resolver
// interface, so it can be used standalone with any predicate for which roots
// are valid.
package candidate

// Kind is the kind of a utility candidate.
type Kind int

const (
	// Static is a utility with no value, e.g. "flex".
	Static Kind = iota
	// Functional is a utility taking a value, e.g. "bg-red-500", "p-[3px]".
	Functional
	// Arbitrary is an arbitrary property, e.g. "[color:red]".
	Arbitrary
)

// ValueKind distinguishes named theme values from arbitrary bracketed values.
type ValueKind int

const (
	// NamedValue is a theme/scale key, e.g. "red-500", "4".
	NamedValue ValueKind = iota
	// ArbitraryValue is a bracketed value, e.g. "#abc", "3px".
	ArbitraryValue
)

// Value is the value portion of a functional candidate.
type Value struct {
	Kind ValueKind
	// Value is the raw value: "red-500" for named, "#abc" for arbitrary.
	Value string
	// DataType is an optional type hint for arbitrary values, e.g. "length"
	// in "w-[length:var(--x)]". Empty when absent.
	DataType string
	// Fraction holds the original "a/b" string when the value is a fraction
	// such as "1/2" (where "/2" is NOT a modifier). Empty otherwise.
	Fraction string
}

// ModifierKind distinguishes named from arbitrary modifiers.
type ModifierKind int

const (
	// NamedModifier is e.g. "/50".
	NamedModifier ModifierKind = iota
	// ArbitraryModifier is e.g. "/[50%]".
	ArbitraryModifier
)

// Modifier is the "/..." portion of a candidate (opacity, line-height, etc.).
type Modifier struct {
	Kind  ModifierKind
	Value string
}

// VariantKind is the kind of a variant.
type VariantKind int

const (
	// StaticVariant is e.g. "hover", "md", "dark".
	StaticVariant VariantKind = iota
	// FunctionalVariant is e.g. "aria-disabled", "data-[open]".
	FunctionalVariant
	// ArbitraryVariant is e.g. "[&>*]", "[@media(...)]".
	ArbitraryVariant
	// CompoundVariant wraps another variant, e.g. "group-hover".
	CompoundVariant
)

// Variant is one variant of a candidate.
type Variant struct {
	Kind     VariantKind
	Root     string    // "hover", "aria", "group"
	Value    *Value    // functional variant value
	Modifier *Modifier // functional variant modifier
	Selector string    // arbitrary variant inner selector / at-rule
	Relative bool      // arbitrary selector containing '&'
	Variant  *Variant  // compound inner variant
}

// Candidate is a fully parsed class.
type Candidate struct {
	Kind      Kind
	Root      string    // "bg", "flex"; for Arbitrary this is empty
	Value     *Value    // nil for static
	Modifier  *Modifier // nil when absent
	Property  string    // arbitrary property name (Kind == Arbitrary)
	ArbValue  string    // arbitrary property value (Kind == Arbitrary)
	Variants  []Variant // innermost-first (variants[0] is closest to utility)
	Important bool
	Negative  bool
	Raw       string
}

// Resolver answers which roots are registered. The candidate parser uses it to
// pick the correct utility root and classify variants.
type Resolver interface {
	IsStaticUtility(name string) bool
	IsFunctionalUtility(root string) bool
	IsStaticVariant(name string) bool
	IsFunctionalVariant(root string) bool
	IsCompoundVariant(root string) bool
}
