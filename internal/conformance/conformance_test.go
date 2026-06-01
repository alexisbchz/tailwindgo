package conformance

import (
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/alexisbchz/tailwindgo/compiler"
	"github.com/alexisbchz/tailwindgo/css"
)

type fixture struct {
	Candidate string `json:"candidate"`
	CSS       string `json:"css"`
}

func loadFixtures(t *testing.T) []fixture {
	t.Helper()
	data, err := os.ReadFile("testdata/conformance.json")
	if err != nil {
		t.Fatalf("read fixtures: %v", err)
	}
	var fs []fixture
	if err := json.Unmarshal(data, &fs); err != nil {
		t.Fatalf("parse fixtures: %v", err)
	}
	return fs
}

// ourOutput compiles a candidate with our engine.
func ourOutput(candidate string) (string, error) {
	c, err := compiler.New("@tailwind utilities;\n")
	if err != nil {
		return "", err
	}
	c.Add(candidate)
	return c.BuildCSS(css.DefaultPrintOptions())
}

func TestConformance(t *testing.T) {
	fs := loadFixtures(t)

	var pass, contentMatch, fail, skipped int
	var failures []string

	for _, f := range fs {
		if strings.HasPrefix(f.CSS, "__ERROR__") {
			skipped++
			continue
		}
		want, err := Canonicalize(f.CSS)
		if err != nil {
			t.Fatalf("canon reference %q: %v\n%s", f.Candidate, err, f.CSS)
		}
		ours, err := ourOutput(f.Candidate)
		if err != nil {
			fail++
			failures = append(failures, f.Candidate+"  [our compile error: "+err.Error()+"]")
			continue
		}
		got, err := Canonicalize(ours)
		if err != nil {
			t.Fatalf("canon ours %q: %v\n%s", f.Candidate, err, ours)
		}

		switch {
		case Render(got) == Render(want):
			pass++
		case RenderSorted(got) == RenderSorted(want):
			contentMatch++ // same content, different order
			failures = append(failures, f.Candidate+"  [ordering differs]")
		default:
			fail++
			if len(failures) < 400 {
				failures = append(failures, diffLine(f.Candidate, want, got))
			}
		}
	}

	total := len(fs) - skipped
	exact := pass
	t.Logf("CONFORMANCE: %d/%d exact (%.1f%%), +%d content-match (order only), %d fail, %d skipped(ref-unsupported)",
		exact, total, 100*float64(exact)/float64(total), contentMatch, fail-countOrderingOnly(failures)*0, skipped)
	t.Logf("exact-or-content: %d/%d (%.1f%%)", exact+contentMatch, total, 100*float64(exact+contentMatch)/float64(total))

	// Show a sample of failures for iteration.
	sort.Strings(failures)
	show := 40
	for i, f := range failures {
		if i >= show {
			t.Logf("... and %d more failures", len(failures)-show)
			break
		}
		t.Logf("FAIL %s", f)
	}
}

func countOrderingOnly(fs []string) int { return 0 }

func diffLine(cand string, want, got []Leaf) string {
	var b strings.Builder
	b.WriteString(cand + "\n")
	w := map[string]bool{}
	for _, l := range want {
		w[l.String()] = true
	}
	g := map[string]bool{}
	for _, l := range got {
		g[l.String()] = true
	}
	for _, l := range want {
		if !g[l.String()] {
			b.WriteString("    - want: " + l.String() + "\n")
		}
	}
	for _, l := range got {
		if !w[l.String()] {
			b.WriteString("    + got:  " + l.String() + "\n")
		}
	}
	return strings.TrimRight(b.String(), "\n")
}
