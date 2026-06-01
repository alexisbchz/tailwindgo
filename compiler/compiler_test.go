package compiler

import (
	"strings"
	"testing"

	"github.com/alexisbchz/tailwindgo/css"
)

func build(t *testing.T, input string, classes ...string) string {
	t.Helper()
	c, err := New(input)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	c.Add(classes...)
	out, err := c.BuildCSS(css.MinifyOptions())
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return out
}

func TestBuild_BasicUtilities(t *testing.T) {
	got := build(t, "@tailwind utilities;", "flex", "p-4")
	if !strings.Contains(got, ".flex{display:flex}") {
		t.Errorf("missing flex: %s", got)
	}
	if !strings.Contains(got, ".p-4{padding:calc(var(--spacing) * 4)}") {
		t.Errorf("missing p-4: %s", got)
	}
}

func TestBuild_EmitsUsedThemeVars(t *testing.T) {
	got := build(t, "@tailwind utilities;", "bg-red-500")
	if !strings.Contains(got, "--color-red-500:oklch(63.7% 0.237 25.331)") {
		t.Errorf(":root var not emitted: %s", got)
	}
	if !strings.Contains(got, ".bg-red-500{background-color:var(--color-red-500)}") {
		t.Errorf("bg rule missing: %s", got)
	}
	// Unused colors must NOT be emitted.
	if strings.Contains(got, "--color-blue-500") {
		t.Errorf("unused var leaked: %s", got)
	}
}

func TestBuild_Variant_Hover(t *testing.T) {
	// Nested output with the (hover: hover) media guard.
	got := build(t, "@tailwind utilities;", "hover:bg-red-500")
	want := ".hover\\:bg-red-500{&:hover{@media (hover: hover){background-color:var(--color-red-500)}}}"
	if !strings.Contains(got, want) {
		t.Errorf("hover output wrong: %s", got)
	}
}

func TestBuild_Variant_Responsive(t *testing.T) {
	got := build(t, "@tailwind utilities;", "md:flex")
	if !strings.Contains(got, ".md\\:flex{@media (min-width: 48rem){display:flex}}") {
		t.Errorf("responsive wrong: %s", got)
	}
}

func TestBuild_Variant_GroupHover(t *testing.T) {
	got := build(t, "@tailwind utilities;", "group-hover:flex")
	want := ".group-hover\\:flex{&:is(:where(.group):hover *){@media (hover: hover){display:flex}}}"
	if !strings.Contains(got, want) {
		t.Errorf("group-hover wrong: %s", got)
	}
}

func TestBuild_StackedVariants(t *testing.T) {
	// md (outer media) wraps hover (&:hover + hover media) wraps decls.
	got := build(t, "@tailwind utilities;", "md:hover:bg-red-500")
	if !strings.Contains(got, ".md\\:hover\\:bg-red-500{@media (min-width: 48rem){&:hover{@media (hover: hover){") {
		t.Errorf("stacked variants wrong: %s", got)
	}
}

func TestBuild_Important(t *testing.T) {
	got := build(t, "@tailwind utilities;", "flex!")
	if !strings.Contains(got, "display:flex!important") {
		t.Errorf("important wrong: %s", got)
	}
}

func TestBuild_ThemeOverride(t *testing.T) {
	in := "@theme { --color-red-500: #ff0000; }\n@tailwind utilities;"
	got := build(t, in, "bg-red-500")
	if !strings.Contains(got, "--color-red-500:#ff0000") {
		t.Errorf("theme override not applied: %s", got)
	}
}

func TestBuild_Apply(t *testing.T) {
	in := "@tailwind utilities;\n.btn { @apply flex p-4; }"
	got := build(t, in, "")
	if !strings.Contains(got, ".btn{display:flex;padding:calc(var(--spacing) * 4)}") {
		t.Errorf("@apply wrong: %s", got)
	}
}

func TestBuild_PassThroughCSS(t *testing.T) {
	in := ".custom { color: red; }\n@tailwind utilities;"
	got := build(t, in, "flex")
	if !strings.Contains(got, ".custom{color:red}") {
		t.Errorf("custom CSS dropped: %s", got)
	}
}

func TestBuild_Deterministic(t *testing.T) {
	in := "@tailwind utilities;"
	a := build(t, in, "p-4", "flex", "bg-red-500", "hover:flex")
	b := build(t, in, "hover:flex", "bg-red-500", "flex", "p-4")
	if a != b {
		t.Errorf("non-deterministic order:\nA: %s\nB: %s", a, b)
	}
}

func TestVarsIn(t *testing.T) {
	got := varsIn("color-mix(in oklab, var(--color-red-500) 50%, var(--x, 0))")
	if len(got) != 2 || got[0] != "--color-red-500" || got[1] != "--x" {
		t.Errorf("varsIn = %v", got)
	}
}
