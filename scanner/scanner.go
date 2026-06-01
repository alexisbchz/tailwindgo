package scanner

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Scanner walks source roots and extracts candidate class names.
type Scanner struct {
	// Extensions to scan (lowercase, with dot). Empty means a sensible default.
	Extensions []string
	// SkipDirs are directory base names to skip entirely.
	SkipDirs []string
	// MaxWorkers bounds concurrent file reads (default: GOMAXPROCS).
	MaxWorkers int
}

// DefaultExtensions are the file types scanned by default.
var DefaultExtensions = []string{
	".html", ".htm", ".js", ".jsx", ".ts", ".tsx", ".vue", ".svelte",
	".php", ".erb", ".templ", ".gohtml", ".tmpl", ".md", ".mdx", ".astro",
}

// DefaultSkipDirs are never descended into.
var DefaultSkipDirs = []string{
	".git", "node_modules", "vendor", "dist", "build", ".next", ".svelte-kit",
}

// New returns a scanner with default settings.
func New() *Scanner {
	return &Scanner{Extensions: DefaultExtensions, SkipDirs: DefaultSkipDirs}
}

// Scan walks the given roots and returns unique candidate strings in a stable
// (sorted by file path, then first-appearance) order.
func (s *Scanner) Scan(roots []string) ([]string, error) {
	files, err := s.collectFiles(roots)
	if err != nil {
		return nil, err
	}
	sort.Strings(files)

	// Read & extract per file concurrently.
	type result struct {
		idx  int
		toks []string
	}
	workers := s.MaxWorkers
	if workers <= 0 {
		workers = 8
	}
	jobs := make(chan int)
	results := make([]result, len(files))
	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range jobs {
				data, err := os.ReadFile(files[idx])
				if err != nil {
					results[idx] = result{idx, nil}
					continue
				}
				results[idx] = result{idx, ExtractFromString(string(data))}
			}
		}()
	}
	for i := range files {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	// Merge preserving file order, dedup across files.
	seen := make(map[string]struct{})
	var out []string
	for _, r := range results {
		for _, tok := range r.toks {
			if _, ok := seen[tok]; ok {
				continue
			}
			seen[tok] = struct{}{}
			out = append(out, tok)
		}
	}
	return out, nil
}

func (s *Scanner) collectFiles(roots []string) ([]string, error) {
	skip := make(map[string]bool, len(s.SkipDirs))
	for _, d := range s.SkipDirs {
		skip[d] = true
	}
	exts := s.Extensions
	if len(exts) == 0 {
		exts = DefaultExtensions
	}
	extOK := make(map[string]bool, len(exts))
	for _, e := range exts {
		extOK[strings.ToLower(e)] = true
	}

	var files []string
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			files = append(files, root)
			continue
		}
		err = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if skip[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			if extOK[strings.ToLower(filepath.Ext(path))] {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}
