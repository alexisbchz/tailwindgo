// Package utilities holds the utility registry and the built-in Tailwind
// utilities. A Utility compiles a parsed candidate into CSS declarations.
package utilities

import (
	"github.com/alexisbchz/tailwindgo/candidate"
	"github.com/alexisbchz/tailwindgo/css"
	"github.com/alexisbchz/tailwindgo/theme"
)

// CompileFn turns a candidate into CSS nodes. Returning nil means "not handled"
// (the candidate is invalid for this utility).
type CompileFn func(c candidate.Candidate, t *theme.Theme) []css.Node

// Registry maps utility roots to their compile functions.
type Registry struct {
	statics     map[string]CompileFn
	functionals map[string]CompileFn
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{
		statics:     map[string]CompileFn{},
		functionals: map[string]CompileFn{},
	}
}

// AddStatic registers a static utility (exact name match).
func (r *Registry) AddStatic(name string, fn CompileFn) { r.statics[name] = fn }

// AddFunctional registers a functional utility root.
func (r *Registry) AddFunctional(root string, fn CompileFn) { r.functionals[root] = fn }

// IsStatic reports whether name is a registered static utility.
func (r *Registry) IsStatic(name string) bool { _, ok := r.statics[name]; return ok }

// IsFunctional reports whether root is a registered functional utility.
func (r *Registry) IsFunctional(root string) bool { _, ok := r.functionals[root]; return ok }

// Compile compiles a candidate into CSS nodes, or returns ok=false.
func (r *Registry) Compile(c candidate.Candidate, t *theme.Theme) ([]css.Node, bool) {
	switch c.Kind {
	case candidate.Static:
		if fn, ok := r.statics[c.Root]; ok {
			if nodes := fn(c, t); nodes != nil {
				return nodes, true
			}
		}
	case candidate.Functional:
		if fn, ok := r.functionals[c.Root]; ok {
			if nodes := fn(c, t); nodes != nil {
				return nodes, true
			}
		}
	case candidate.Arbitrary:
		// [property:value] compiles directly to a declaration.
		return []css.Node{css.Decl(c.Property, c.ArbValue)}, true
	}
	return nil, false
}

// staticDecls builds a CompileFn emitting fixed declarations.
func staticDecls(pairs ...string) CompileFn {
	return func(candidate.Candidate, *theme.Theme) []css.Node {
		return declsFromPairs(pairs)
	}
}

func declsFromPairs(pairs []string) []css.Node {
	out := make([]css.Node, 0, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, css.Decl(pairs[i], pairs[i+1]))
	}
	return out
}
