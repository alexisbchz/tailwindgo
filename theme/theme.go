// Package theme implements the Tailwind theme: an ordered set of CSS custom
// properties grouped by namespace (e.g. --color-*, --spacing, --breakpoint-*).
package theme

import "strings"

// Options is a bitset of per-entry theme flags.
type Options uint8

const (
	// Inline emits the resolved value directly instead of a var() reference.
	Inline Options = 1 << iota
	// Reference means the value is only referenced, never emitted to :root.
	Reference
	// FromDefault marks a value originating from the default theme (overridable).
	FromDefault
)

// Entry is a single theme value.
type Entry struct {
	Value   string
	Options Options
}

// Theme is an ordered map of theme variable name -> entry.
type Theme struct {
	Prefix string
	keys   []string
	values map[string]Entry
}

// New returns an empty theme.
func New() *Theme {
	return &Theme{values: make(map[string]Entry)}
}

// Add inserts or overwrites a theme variable (name includes the leading "--").
func (t *Theme) Add(name, value string, opts Options) {
	if _, exists := t.values[name]; !exists {
		t.keys = append(t.keys, name)
	}
	t.values[name] = Entry{Value: value, Options: opts}
}

// Get returns the raw value of a variable.
func (t *Theme) Get(name string) (string, bool) {
	e, ok := t.values[name]
	return e.Value, ok
}

// Entry returns the full entry for a variable.
func (t *Theme) Entry(name string) (Entry, bool) {
	e, ok := t.values[name]
	return e, ok
}

// Keys returns variable names in insertion order.
func (t *Theme) Keys() []string { return t.keys }

// Resolve looks up a value by namespace and key. namespace is e.g. "--color"
// and key e.g. "red-500"; an empty key resolves the namespace var itself.
func (t *Theme) Resolve(namespace, key string) (string, bool) {
	name := namespace
	if key != "" {
		name = namespace + "-" + key
	}
	return t.Get(name)
}

// VarName returns the var() reference for a namespace+key, honoring prefix.
func (t *Theme) VarName(namespace, key string) string {
	name := namespace
	if key != "" {
		name = namespace + "-" + key
	}
	if t.Prefix != "" {
		// --tw-color-red-500 style prefixing.
		return "--" + t.Prefix + strings.TrimPrefix(name, "--")
	}
	return name
}

// Namespace returns all keys (suffixes) registered under a namespace, in order.
// For "--color" it returns entries like "red-500" -> value.
func (t *Theme) Namespace(namespace string) []KV {
	prefix := namespace + "-"
	var out []KV
	for _, k := range t.keys {
		if strings.HasPrefix(k, prefix) {
			out = append(out, KV{Key: k[len(prefix):], Value: t.values[k].Value})
		}
	}
	return out
}

// KV is a namespace key/value pair.
type KV struct {
	Key   string
	Value string
}
