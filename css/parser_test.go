package css

import (
	"strings"
	"testing"
)

func TestParse_Declaration(t *testing.T) {
	ast, err := Parse(".a { color: red; background: blue }")
	if err != nil {
		t.Fatal(err)
	}
	rule, ok := ast.Nodes[0].(*StyleRule)
	if !ok {
		t.Fatalf("expected StyleRule, got %T", ast.Nodes[0])
	}
	if rule.Selector != ".a" {
		t.Errorf("selector = %q", rule.Selector)
	}
	if len(rule.Nodes) != 2 {
		t.Fatalf("expected 2 declarations, got %d", len(rule.Nodes))
	}
	d0 := rule.Nodes[0].(*Declaration)
	if d0.Property != "color" || d0.Value != "red" {
		t.Errorf("decl0 = %+v", d0)
	}
	// Trailing declaration without semicolon still parsed.
	d1 := rule.Nodes[1].(*Declaration)
	if d1.Property != "background" || d1.Value != "blue" {
		t.Errorf("decl1 = %+v", d1)
	}
}

func TestParse_Important(t *testing.T) {
	ast, _ := Parse(".a { color: red !important; }")
	d := ast.Nodes[0].(*StyleRule).Nodes[0].(*Declaration)
	if !d.Important || d.Value != "red" {
		t.Errorf("important not parsed: %+v", d)
	}
}

func TestParse_CustomProperty(t *testing.T) {
	ast, _ := Parse(":root { --color-red-500: #ef4444; }")
	d := ast.Nodes[0].(*StyleRule).Nodes[0].(*Declaration)
	if d.Property != "--color-red-500" || d.Value != "#ef4444" {
		t.Errorf("custom prop = %+v", d)
	}
}

func TestParse_NestedAndAtRule(t *testing.T) {
	ast, err := Parse("@media (min-width: 768px) { .a { color: red; } }")
	if err != nil {
		t.Fatal(err)
	}
	at := ast.Nodes[0].(*AtRule)
	if at.Name != "media" || at.Params != "(min-width: 768px)" {
		t.Errorf("atrule = %+v", at)
	}
	if !at.Block || len(at.Nodes) != 1 {
		t.Fatalf("expected block with 1 child")
	}
	if _, ok := at.Nodes[0].(*StyleRule); !ok {
		t.Errorf("expected nested StyleRule")
	}
}

func TestParse_StatementAtRule(t *testing.T) {
	ast, _ := Parse(`@import "foo.css"; @tailwind utilities;`)
	a0 := ast.Nodes[0].(*AtRule)
	if a0.Name != "import" || a0.Block || a0.Params != `"foo.css"` {
		t.Errorf("import = %+v", a0)
	}
	a1 := ast.Nodes[1].(*AtRule)
	if a1.Name != "tailwind" || a1.Params != "utilities" {
		t.Errorf("tailwind = %+v", a1)
	}
}

func TestParse_SemicolonInsideParens(t *testing.T) {
	// url() / data URIs may contain ; — must not split.
	ast, _ := Parse(`.a { background: url(data:image/svg+xml;base64,AAAA); }`)
	d := ast.Nodes[0].(*StyleRule).Nodes[0].(*Declaration)
	if d.Value != "url(data:image/svg+xml;base64,AAAA)" {
		t.Errorf("value = %q", d.Value)
	}
}

func TestParse_Comment(t *testing.T) {
	ast, _ := Parse("/* hello */ .a { color: red; }")
	if _, ok := ast.Nodes[0].(*Comment); !ok {
		t.Errorf("expected leading comment, got %T", ast.Nodes[0])
	}
}

func TestParse_Errors(t *testing.T) {
	cases := []string{
		".a { color: red; ",      // missing }
		".a { color: 'unterm; }", // unterminated string
		"} extra",                // stray close
		".a { /* unterm",         // unterminated comment
	}
	for _, in := range cases {
		if _, err := Parse(in); err == nil {
			t.Errorf("expected error for %q", in)
		}
	}
}

func TestRoundTrip(t *testing.T) {
	inputs := []string{
		".a {\n  color: red;\n}\n",
		"@media (min-width: 768px) {\n  .a {\n    color: red;\n  }\n}\n",
		":root {\n  --x: 1px;\n}\n",
	}
	for _, in := range inputs {
		ast, err := Parse(in)
		if err != nil {
			t.Fatalf("parse %q: %v", in, err)
		}
		got := ast.String()
		if got != in {
			t.Errorf("round-trip mismatch:\n--- in ---\n%s\n--- got ---\n%s", in, got)
		}
	}
}

func TestPrint_Minify(t *testing.T) {
	ast, _ := Parse(".a { color: red; background: blue; }")
	var b strings.Builder
	_, _ = ast.WriteTo(&b, MinifyOptions(), 0)
	if got := b.String(); got != ".a{color:red;background:blue}" {
		t.Errorf("minified = %q", got)
	}
}

func TestOptimize_FlattensWrappers(t *testing.T) {
	nodes := []Node{
		&Context{Nodes: []Node{Decl("color", "red")}},
		&AtRoot{Nodes: []Node{Rule(".hoisted", Decl("x", "1"))}},
		Rule(".keep", Decl("y", "2")),
	}
	out := Optimize(nodes)
	// Context flattened to its decl, .keep stays, AtRoot hoisted to end.
	if len(out) != 3 {
		t.Fatalf("expected 3 nodes, got %d", len(out))
	}
	if _, ok := out[0].(*Declaration); !ok {
		t.Errorf("out[0] = %T, want Declaration", out[0])
	}
	if r, ok := out[2].(*StyleRule); !ok || r.Selector != ".hoisted" {
		t.Errorf("out[2] = %v, want hoisted rule", out[2])
	}
}

func FuzzParse(f *testing.F) {
	f.Add(".a { color: red; }")
	f.Add("@media x { .b:hover { --v: calc(1px + 2px); } }")
	f.Fuzz(func(t *testing.T, s string) {
		// The safety property is that parsing arbitrary bytes never panics and
		// serialization of a successful parse never panics. (Byte-exact
		// round-tripping is asserted separately on valid inputs in
		// TestRoundTrip; it cannot hold for arbitrary malformed fragments.)
		ast, err := Parse(s)
		if err != nil {
			return
		}
		_ = ast.String()
	})
}
