package scanner

import (
	"os"
	"path/filepath"
	"testing"
)

func has(toks []string, want string) bool {
	for _, t := range toks {
		if t == want {
			return true
		}
	}
	return false
}

func TestExtract_HTML(t *testing.T) {
	html := `<div class="flex items-center p-4 hover:bg-red-500">`
	toks := ExtractFromString(html)
	for _, want := range []string{"flex", "items-center", "p-4", "hover:bg-red-500"} {
		if !has(toks, want) {
			t.Errorf("missing %q in %v", want, toks)
		}
	}
}

func TestExtract_Arbitrary(t *testing.T) {
	src := `className={'p-[3px] [&>*]:flex bg-[#abc] grid-cols-[1fr_2fr]'}`
	toks := ExtractFromString(src)
	for _, want := range []string{"p-[3px]", "[&>*]:flex", "bg-[#abc]", "grid-cols-[1fr_2fr]"} {
		if !has(toks, want) {
			t.Errorf("missing %q in %v", want, toks)
		}
	}
}

func TestExtract_Dedup(t *testing.T) {
	toks := ExtractFromString("flex flex flex p-4")
	count := 0
	for _, x := range toks {
		if x == "flex" {
			count++
		}
	}
	if count != 1 {
		t.Errorf("expected 1 flex, got %d (%v)", count, toks)
	}
}

func TestExtract_Modifier(t *testing.T) {
	toks := ExtractFromString(`class="bg-red-500/50 md:hover:underline"`)
	if !has(toks, "bg-red-500/50") || !has(toks, "md:hover:underline") {
		t.Errorf("modifier/variant extraction failed: %v", toks)
	}
}

func TestScan_Directory(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"),
		[]byte(`<a class="flex p-4">`), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(dir, "node_modules")
	_ = os.Mkdir(sub, 0o755)
	_ = os.WriteFile(filepath.Join(sub, "junk.html"), []byte(`<b class="should-not-appear">`), 0o644)

	toks, err := New().Scan([]string{dir})
	if err != nil {
		t.Fatal(err)
	}
	if !has(toks, "flex") || !has(toks, "p-4") {
		t.Errorf("scan missed classes: %v", toks)
	}
	if has(toks, "should-not-appear") {
		t.Errorf("node_modules was not skipped: %v", toks)
	}
}

func TestScan_Deterministic(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a.html"), []byte(`<a class="flex p-4 m-2">`), 0o644)
	_ = os.WriteFile(filepath.Join(dir, "b.html"), []byte(`<a class="grid gap-4 flex">`), 0o644)
	first, _ := New().Scan([]string{dir})
	for i := 0; i < 5; i++ {
		again, _ := New().Scan([]string{dir})
		if len(first) != len(again) {
			t.Fatalf("nondeterministic length")
		}
		for j := range first {
			if first[j] != again[j] {
				t.Fatalf("nondeterministic order at %d: %v vs %v", j, first, again)
			}
		}
	}
}

func FuzzExtract(f *testing.F) {
	f.Add(`<div class="flex p-[3px] hover:bg-red-500/50">`)
	f.Add("garbage [[[ ]]] ::: /// !!!")
	f.Fuzz(func(t *testing.T, s string) {
		_ = ExtractFromString(s) // must not panic
	})
}
