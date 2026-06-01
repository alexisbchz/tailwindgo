package candidate

import "testing"

// mockResolver implements Resolver for tests.
type mockResolver struct {
	static     map[string]bool
	functional map[string]bool
	sVariant   map[string]bool
	fVariant   map[string]bool
	cVariant   map[string]bool
}

func newResolver() *mockResolver {
	return &mockResolver{
		static:     set("flex", "block", "hidden", "italic", "underline"),
		functional: set("bg", "text", "p", "px", "m", "mt", "w", "h", "border", "inset-x", "inset"),
		sVariant:   set("hover", "focus", "md", "lg", "dark", "before"),
		fVariant:   set("aria", "data", "min", "max", "supports"),
		cVariant:   set("group", "peer", "has", "not"),
	}
}

func set(xs ...string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

func (r *mockResolver) IsStaticUtility(n string) bool     { return r.static[n] }
func (r *mockResolver) IsFunctionalUtility(n string) bool { return r.functional[n] }
func (r *mockResolver) IsStaticVariant(n string) bool     { return r.sVariant[n] }
func (r *mockResolver) IsFunctionalVariant(n string) bool { return r.fVariant[n] }
func (r *mockResolver) IsCompoundVariant(n string) bool   { return r.cVariant[n] }

func TestParse_Static(t *testing.T) {
	c, ok := Parse("flex", newResolver())
	if !ok || c.Kind != Static || c.Root != "flex" {
		t.Fatalf("got %+v ok=%v", c, ok)
	}
}

func TestParse_FunctionalNamed(t *testing.T) {
	c, ok := Parse("bg-red-500", newResolver())
	if !ok || c.Kind != Functional || c.Root != "bg" {
		t.Fatalf("got %+v ok=%v", c, ok)
	}
	if c.Value == nil || c.Value.Kind != NamedValue || c.Value.Value != "red-500" {
		t.Fatalf("value = %+v", c.Value)
	}
}

func TestParse_LongestRoot(t *testing.T) {
	// inset-x is registered and must win over inset.
	c, ok := Parse("inset-x-0", newResolver())
	if !ok || c.Root != "inset-x" || c.Value.Value != "0" {
		t.Fatalf("got root=%q val=%+v ok=%v", c.Root, c.Value, ok)
	}
}

func TestParse_ArbitraryValue(t *testing.T) {
	c, _ := Parse("p-[3px]", newResolver())
	if c.Root != "p" || c.Value.Kind != ArbitraryValue || c.Value.Value != "3px" {
		t.Fatalf("got %+v", c)
	}
}

func TestParse_ArbitraryValueWithType(t *testing.T) {
	c, _ := Parse("w-[length:var(--x)]", newResolver())
	if c.Value.DataType != "length" || c.Value.Value != "var(--x)" {
		t.Fatalf("got %+v", c.Value)
	}
}

func TestParse_ArbitraryProperty(t *testing.T) {
	c, ok := Parse("[color:red]", newResolver())
	if !ok || c.Kind != Arbitrary || c.Property != "color" || c.ArbValue != "red" {
		t.Fatalf("got %+v ok=%v", c, ok)
	}
}

func TestParse_Modifier(t *testing.T) {
	c, _ := Parse("bg-red-500/50", newResolver())
	if c.Root != "bg" || c.Value.Value != "red-500" {
		t.Fatalf("root/value = %+v", c)
	}
	if c.Modifier == nil || c.Modifier.Kind != NamedModifier || c.Modifier.Value != "50" {
		t.Fatalf("modifier = %+v", c.Modifier)
	}
}

func TestParse_ArbitraryModifier(t *testing.T) {
	c, _ := Parse("bg-red-500/[33%]", newResolver())
	if c.Modifier == nil || c.Modifier.Kind != ArbitraryModifier || c.Modifier.Value != "33%" {
		t.Fatalf("modifier = %+v", c.Modifier)
	}
}

func TestParse_Fraction(t *testing.T) {
	// w-1/2 is a fraction value, NOT a modifier.
	c, ok := Parse("w-1/2", newResolver())
	if !ok || c.Root != "w" || c.Modifier != nil {
		t.Fatalf("got %+v ok=%v", c, ok)
	}
	if c.Value.Value != "1/2" || c.Value.Fraction != "1/2" {
		t.Fatalf("value = %+v", c.Value)
	}
}

func TestParse_Important(t *testing.T) {
	for _, in := range []string{"flex!", "!flex"} {
		c, ok := Parse(in, newResolver())
		if !ok || !c.Important || c.Root != "flex" {
			t.Errorf("%q -> %+v ok=%v", in, c, ok)
		}
	}
}

func TestParse_Negative(t *testing.T) {
	c, ok := Parse("-mt-4", newResolver())
	if !ok || !c.Negative || c.Root != "mt" || c.Value.Value != "4" {
		t.Fatalf("got %+v ok=%v", c, ok)
	}
}

func TestParse_Variants(t *testing.T) {
	c, ok := Parse("hover:md:bg-red-500/50", newResolver())
	if !ok {
		t.Fatal("not ok")
	}
	// innermost-first: md then hover.
	if len(c.Variants) != 2 {
		t.Fatalf("variants = %+v", c.Variants)
	}
	if c.Variants[0].Root != "md" || c.Variants[1].Root != "hover" {
		t.Fatalf("variant order = %q,%q", c.Variants[0].Root, c.Variants[1].Root)
	}
	if c.Root != "bg" || c.Modifier == nil || c.Modifier.Value != "50" {
		t.Fatalf("base = %+v", c)
	}
}

func TestParse_ArbitraryVariant(t *testing.T) {
	c, ok := Parse("[&>*]:flex", newResolver())
	if !ok || len(c.Variants) != 1 {
		t.Fatalf("got %+v ok=%v", c, ok)
	}
	v := c.Variants[0]
	if v.Kind != ArbitraryVariant || v.Selector != "&>*" || !v.Relative {
		t.Fatalf("variant = %+v", v)
	}
}

func TestParse_CompoundVariant(t *testing.T) {
	c, ok := Parse("group-hover:flex", newResolver())
	if !ok || len(c.Variants) != 1 {
		t.Fatalf("got %+v ok=%v", c, ok)
	}
	v := c.Variants[0]
	if v.Kind != CompoundVariant || v.Root != "group" || v.Variant == nil || v.Variant.Root != "hover" {
		t.Fatalf("compound = %+v inner=%+v", v, v.Variant)
	}
}

func TestParse_FunctionalVariant(t *testing.T) {
	c, ok := Parse("aria-[expanded=true]:flex", newResolver())
	if !ok {
		t.Fatal("not ok")
	}
	v := c.Variants[0]
	if v.Kind != FunctionalVariant || v.Root != "aria" || v.Value == nil || v.Value.Value != "expanded=true" {
		t.Fatalf("variant = %+v", v)
	}
}

func TestParse_Unknown(t *testing.T) {
	for _, in := range []string{"notathing", "zzz-4", "", "bogus:flex"} {
		if _, ok := Parse(in, newResolver()); ok {
			t.Errorf("expected not-ok for %q", in)
		}
	}
}

func FuzzParse(f *testing.F) {
	r := newResolver()
	for _, s := range []string{"hover:bg-red-500/50", "[&>*]:p-[3px]", "-mt-4!", "group-hover:flex"} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		_, _ = Parse(s, r) // must not panic
	})
}
