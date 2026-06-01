package theme

import "testing"

func TestDefault_Colors(t *testing.T) {
	th := Default()
	v, ok := th.Get("--color-red-500")
	if !ok || v != "oklch(63.7% 0.237 25.331)" {
		t.Fatalf("red-500 = %q ok=%v", v, ok)
	}
}

func TestDefault_Spacing(t *testing.T) {
	th := Default()
	if v, ok := th.Get("--spacing"); !ok || v != "0.25rem" {
		t.Fatalf("spacing = %q ok=%v", v, ok)
	}
}

func TestDefault_Breakpoint(t *testing.T) {
	th := Default()
	if v, _ := th.Get("--breakpoint-md"); v != "48rem" {
		t.Fatalf("breakpoint-md = %q", v)
	}
}

func TestResolve(t *testing.T) {
	th := Default()
	if v, ok := th.Resolve("--color", "blue-500"); !ok || v == "" {
		t.Fatalf("resolve blue-500 failed: %q %v", v, ok)
	}
}

func TestNamespace(t *testing.T) {
	th := Default()
	colors := th.Namespace("--color")
	if len(colors) < 50 {
		t.Fatalf("expected many colors, got %d", len(colors))
	}
	found := false
	for _, kv := range colors {
		if kv.Key == "red-500" {
			found = true
		}
	}
	if !found {
		t.Error("red-500 not in --color namespace")
	}
}

func TestOverride(t *testing.T) {
	th := Default()
	if err := th.LoadCSS("@theme { --color-red-500: #ff0000; }", 0); err != nil {
		t.Fatal(err)
	}
	if v, _ := th.Get("--color-red-500"); v != "#ff0000" {
		t.Fatalf("override failed: %q", v)
	}
}

func TestInlineFlag(t *testing.T) {
	th := New()
	_ = th.LoadCSS("@theme inline { --x: 1px; }", 0)
	e, _ := th.Entry("--x")
	if e.Options&Inline == 0 {
		t.Errorf("expected Inline flag, got %b", e.Options)
	}
}
