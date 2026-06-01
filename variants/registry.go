// Package variants holds the variant registry and built-in Tailwind variants.
// A variant transforms a compiled rule (e.g. wraps its selector in :hover or
// nests it inside an @media query).
package variants

import (
	"strings"

	"github.com/alexisbchz/tailwindgo/candidate"
	"github.com/alexisbchz/tailwindgo/css"
	"github.com/alexisbchz/tailwindgo/theme"
)

// ApplyFn wraps a candidate's content for a variant and returns the new content.
//
// Variants nest using native CSS nesting ('&'): a pseudo-class wraps content in
// an "&:hover { ... }" rule, a responsive variant wraps it in "@media ... { }",
// and so on. Variants are applied innermost-first, so the returned content from
// one variant becomes the input to the next (outer) one. ok=false means the
// variant cannot apply.
type ApplyFn func(content []css.Node, v candidate.Variant, t *theme.Theme) ([]css.Node, bool)

// Variant describes a registered variant.
type Variant struct {
	Kind  candidate.VariantKind
	Order int
	Apply ApplyFn
}

// Registry maps variant names/roots to their definitions.
type Registry struct {
	statics    map[string]*Variant
	functional map[string]*Variant
	compound   map[string]*Variant
	order      int
}

// NewRegistry returns an empty registry.
func NewRegistry() *Registry {
	return &Registry{
		statics:    map[string]*Variant{},
		functional: map[string]*Variant{},
		compound:   map[string]*Variant{},
	}
}

func (r *Registry) nextOrder() int { r.order++; return r.order }

// AddStatic registers a static variant that wraps the selector with a suffix,
// e.g. hover -> "&:hover".
func (r *Registry) AddStatic(name string, apply ApplyFn) {
	r.statics[name] = &Variant{Kind: candidate.StaticVariant, Order: r.nextOrder(), Apply: apply}
}

// AddFunctional registers a functional variant root (aria, data, supports, ...).
func (r *Registry) AddFunctional(root string, apply ApplyFn) {
	r.functional[root] = &Variant{Kind: candidate.FunctionalVariant, Order: r.nextOrder(), Apply: apply}
}

// AddCompound registers a compound variant root (group, peer, has, not, ...).
func (r *Registry) AddCompound(root string, apply ApplyFn) {
	r.compound[root] = &Variant{Kind: candidate.CompoundVariant, Order: r.nextOrder(), Apply: apply}
}

func (r *Registry) IsStatic(name string) bool     { _, ok := r.statics[name]; return ok }
func (r *Registry) IsFunctional(root string) bool { _, ok := r.functional[root]; return ok }
func (r *Registry) IsCompound(root string) bool   { _, ok := r.compound[root]; return ok }

// Order returns a sort key for a variant (larger = applied/sorted later).
func (r *Registry) Order(v candidate.Variant) int {
	switch v.Kind {
	case candidate.StaticVariant:
		if d := r.statics[v.Root]; d != nil {
			return d.Order
		}
	case candidate.FunctionalVariant:
		if d := r.functional[v.Root]; d != nil {
			return d.Order
		}
	case candidate.CompoundVariant:
		if d := r.compound[v.Root]; d != nil {
			return d.Order
		}
	case candidate.ArbitraryVariant:
		return 0
	}
	return 0
}

// Apply applies a single variant, wrapping content and returning new content.
func (r *Registry) Apply(content []css.Node, v candidate.Variant, t *theme.Theme) ([]css.Node, bool) {
	switch v.Kind {
	case candidate.ArbitraryVariant:
		return applyArbitrary(content, v)
	case candidate.StaticVariant:
		if d := r.statics[v.Root]; d != nil {
			return d.Apply(content, v, t)
		}
	case candidate.FunctionalVariant:
		if d := r.functional[v.Root]; d != nil {
			return d.Apply(content, v, t)
		}
	case candidate.CompoundVariant:
		if d := r.compound[v.Root]; d != nil {
			return d.Apply(content, v, t)
		}
	}
	return nil, false
}

// ampRule wraps content in a nesting style rule (e.g. "&:hover { ... }").
func ampRule(selector string, content []css.Node) []css.Node {
	return []css.Node{&css.StyleRule{Selector: selector, Nodes: content}}
}

// atWrap wraps content in an at-rule (e.g. "@media (...) { ... }").
func atWrap(name, params string, content []css.Node) []css.Node {
	return []css.Node{css.At(name, params, content...)}
}

// applyArbitrary handles [selector] / [@media ...] variants.
func applyArbitrary(content []css.Node, v candidate.Variant) ([]css.Node, bool) {
	sel := v.Selector
	if strings.HasPrefix(sel, "@") {
		name, params := splitAt(sel)
		return atWrap(name, params, content), true
	}
	if !strings.Contains(sel, "&") {
		sel = "&" + sel
	}
	return ampRule(sel, content), true
}

func splitAt(s string) (name, params string) {
	s = strings.TrimPrefix(s, "@")
	i := 0
	for i < len(s) && s[i] != ' ' && s[i] != '(' {
		i++
	}
	return s[:i], strings.TrimSpace(s[i:])
}

// replaceAmp substitutes '&' in a selector template with the rule selector.
func replaceAmp(template, current string) string {
	if strings.Contains(template, "&") {
		return strings.ReplaceAll(template, "&", current)
	}
	// No '&': treat as a descendant/pseudo appended to current.
	return current + template
}
