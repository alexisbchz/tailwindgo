package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun_EndToEnd(t *testing.T) {
	dir := t.TempDir()
	// A tiny project: one HTML file with some classes.
	if err := os.WriteFile(filepath.Join(dir, "index.html"),
		[]byte(`<div class="flex p-4 hover:bg-red-500 md:grid">`), 0o644); err != nil {
		t.Fatal(err)
	}
	in := filepath.Join(dir, "in.css")
	_ = os.WriteFile(in, []byte("@tailwind utilities;\n"), 0o644)

	var out bytes.Buffer
	err := run([]string{"-i", in, "--content", dir, "--minify"}, nil, &out)
	if err != nil {
		t.Fatal(err)
	}
	got := out.String()
	checks := []string{
		".flex{display:flex}",
		".p-4{padding:calc(var(--spacing) * 4)}",
		".hover\\:bg-red-500{&:hover{@media (hover: hover){",
		".md\\:grid{@media (min-width: 48rem){display:grid}}",
		"--color-red-500:oklch(63.7% 0.237 25.331)",
	}
	for _, want := range checks {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q\n---\n%s", want, got)
		}
	}
}

func TestRun_Stdin(t *testing.T) {
	in := strings.NewReader("@tailwind utilities;")
	var out bytes.Buffer
	// No content; classes added via a content dir with one file.
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a.html"), []byte(`class="italic"`), 0o644)
	if err := run([]string{"--content", dir}, in, &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "font-style: italic") {
		t.Errorf("stdin path failed: %s", out.String())
	}
}

func TestRun_WriteFile(t *testing.T) {
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "a.html"), []byte(`class="flex"`), 0o644)
	outFile := filepath.Join(dir, "out.css")
	in := strings.NewReader("@tailwind utilities;")
	if err := run([]string{"--content", dir, "-o", outFile}, in, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "display: flex") {
		t.Errorf("file output wrong: %s", data)
	}
}
