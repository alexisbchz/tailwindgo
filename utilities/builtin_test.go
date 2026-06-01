package utilities

import (
	"strings"
	"testing"

	"github.com/alexisbchz/tailwindgo/candidate"
	"github.com/alexisbchz/tailwindgo/css"
	"github.com/alexisbchz/tailwindgo/theme"
)

func setup() (*Registry, *theme.Theme) {
	r := NewRegistry()
	RegisterBuiltins(r)
	return r, theme.Default()
}

// res adapts the registry to candidate.Resolver for parsing in tests.
type res struct{ r *Registry }

func (x res) IsStaticUtility(n string) bool     { return x.r.IsStatic(n) }
func (x res) IsFunctionalUtility(n string) bool { return x.r.IsFunctional(n) }
func (x res) IsStaticVariant(string) bool       { return false }
func (x res) IsFunctionalVariant(string) bool   { return false }
func (x res) IsCompoundVariant(string) bool     { return false }

func compileToCSS(t *testing.T, class string) string {
	t.Helper()
	r, th := setup()
	c, ok := candidate.Parse(class, res{r})
	if !ok {
		t.Fatalf("could not parse %q", class)
	}
	nodes, ok := r.Compile(c, th)
	if !ok {
		t.Fatalf("could not compile %q", class)
	}
	var b strings.Builder
	for _, n := range nodes {
		_, _ = n.WriteTo(&b, css.MinifyOptions(), 0)
		b.WriteByte('\n')
	}
	return strings.TrimSpace(b.String())
}

func TestUtil(t *testing.T) {
	cases := []struct{ class, want string }{
		{"flex", "display:flex"},
		{"hidden", "display:none"},
		{"relative", "position:relative"},
		{"items-center", "align-items:center"},
		{"text-center", "text-align:center"},
		{"p-4", "padding:calc(var(--spacing) * 4)"},
		{"px-2", "padding-inline:calc(var(--spacing) * 2)"},
		{"-mt-4", "margin-top:calc(var(--spacing) * -4)"},
		{"m-auto", "margin:auto"},
		{"gap-4", "gap:calc(var(--spacing) * 4)"},
		{"w-1/2", "width:calc(1 / 2 * 100%)"},
		{"w-full", "width:100%"},
		{"w-[33px]", "width:33px"},
		{"max-w-md", "max-width:var(--container-md)"},
		{"bg-red-500", "background-color:var(--color-red-500)"},
		{"bg-[#abc]", "background-color:#abc"},
		{"bg-white", "background-color:var(--color-white)"},
		{"bg-transparent", "background-color:transparent"},
		{"text-red-500", "color:var(--color-red-500)"},
		{"text-lg", "font-size:var(--text-lg)\nline-height:var(--tw-leading, var(--text-lg--line-height))"},
		{"font-bold", "--tw-font-weight:var(--font-weight-bold)\nfont-weight:var(--font-weight-bold)"},
		{"tracking-wide", "--tw-tracking:var(--tracking-wide)\nletter-spacing:var(--tracking-wide)"},
		{"rounded", "border-radius:0.25rem"},
		{"rounded-lg", "border-radius:var(--radius-lg)"},
		{"border-red-500", "border-color:var(--color-red-500)"},
		{"border-2", "border-style:var(--tw-border-style)\nborder-width:2px"},
		{"z-10", "z-index:10"},
		{"opacity-50", "opacity:50%"},
		{"grid-cols-3", "grid-template-columns:repeat(3, minmax(0, 1fr))"},
		{"[color:red]", "color:red"},
		{"[--my-var:1px]", "--my-var:1px"},
	}
	for _, tc := range cases {
		got := compileToCSS(t, tc.class)
		if got != tc.want {
			t.Errorf("%s:\n got: %s\nwant: %s", tc.class, got, tc.want)
		}
	}
}
