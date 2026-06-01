// Package design wires the theme, utilities and variants into a single
// DesignSystem and provides candidate parsing with caching. It implements
// candidate.Resolver so the candidate parser can classify roots.
package design

import (
	"sync"

	"github.com/alexisbchz/tailwindgo/candidate"
	"github.com/alexisbchz/tailwindgo/theme"
	"github.com/alexisbchz/tailwindgo/utilities"
	"github.com/alexisbchz/tailwindgo/variants"
)

// System is a fully wired design system.
type System struct {
	Theme     *theme.Theme
	Utilities *utilities.Registry
	Variants  *variants.Registry

	mu         sync.RWMutex
	parseCache map[string]parseResult
}

type parseResult struct {
	c  candidate.Candidate
	ok bool
}

// New builds a design system seeded with the default theme and built-ins.
func New() *System {
	th := theme.Default()
	return newWithTheme(th)
}

// NewWithTheme builds a design system using a custom theme (built-ins still
// registered). Breakpoint variants are derived from the theme.
func NewWithTheme(th *theme.Theme) *System {
	return newWithTheme(th)
}

func newWithTheme(th *theme.Theme) *System {
	u := utilities.NewRegistry()
	utilities.RegisterBuiltins(u)

	v := variants.NewRegistry()
	variants.RegisterBuiltins(v)
	variants.RegisterBreakpoints(v, th)

	return &System{
		Theme:      th,
		Utilities:  u,
		Variants:   v,
		parseCache: map[string]parseResult{},
	}
}

// --- candidate.Resolver ---

func (s *System) IsStaticUtility(n string) bool     { return s.Utilities.IsStatic(n) }
func (s *System) IsFunctionalUtility(n string) bool { return s.Utilities.IsFunctional(n) }
func (s *System) IsStaticVariant(n string) bool     { return s.Variants.IsStatic(n) }
func (s *System) IsFunctionalVariant(n string) bool { return s.Variants.IsFunctional(n) }
func (s *System) IsCompoundVariant(n string) bool   { return s.Variants.IsCompound(n) }

// Parse parses a class string into a candidate, memoizing the result.
func (s *System) Parse(class string) (candidate.Candidate, bool) {
	s.mu.RLock()
	if r, ok := s.parseCache[class]; ok {
		s.mu.RUnlock()
		return r.c, r.ok
	}
	s.mu.RUnlock()

	c, ok := candidate.Parse(class, s)

	s.mu.Lock()
	s.parseCache[class] = parseResult{c: c, ok: ok}
	s.mu.Unlock()
	return c, ok
}
