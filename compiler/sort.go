package compiler

import (
	"sort"
	"strings"
)

// propertyOrderList is a coarse CSS property emission order, mirroring the
// intent of Tailwind's property-order table (layout/box first, then spacing,
// typography, colors, effects). Properties not listed sort last, alphabetically.
var propertyOrderList = []string{
	"position", "inset", "top", "right", "bottom", "left", "z-index",
	"order", "grid-template-columns", "grid-template-rows", "grid-column", "grid-row",
	"display", "flex-direction", "flex-wrap", "flex-grow", "flex-shrink", "flex-basis",
	"align-items", "justify-content", "gap", "column-gap", "row-gap",
	"box-sizing", "width", "min-width", "max-width", "height", "min-height", "max-height",
	"margin", "margin-top", "margin-right", "margin-bottom", "margin-left",
	"padding", "padding-top", "padding-right", "padding-bottom", "padding-left",
	"font-family", "font-size", "font-weight", "font-style", "line-height",
	"letter-spacing", "text-align", "text-transform", "text-decoration-line",
	"color", "background-color", "border-radius", "border-width", "border-style",
	"border-color", "box-shadow", "opacity", "fill", "stroke", "overflow", "visibility",
}

var propertyOrderIndex = func() map[string]int {
	m := make(map[string]int, len(propertyOrderList))
	for i, p := range propertyOrderList {
		m[p] = i
	}
	return m
}()

// propertyOrder returns the sort index for a CSS property.
func propertyOrder(prop string) int {
	if i, ok := propertyOrderIndex[prop]; ok {
		return i
	}
	return len(propertyOrderList) + 1
}

// sortCompiled orders compiled candidates deterministically: bare utilities
// before variant-wrapped ones, then by property order, declaration count, and
// finally the class name (lexicographic) as a stable tiebreaker.
func sortCompiled(items []compiled) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := items[i], items[j]
		if a.variantSort != b.variantSort {
			return a.variantSort < b.variantSort
		}
		if a.propIndex != b.propIndex {
			return a.propIndex < b.propIndex
		}
		if a.declCount != b.declCount {
			return a.declCount < b.declCount
		}
		return strings.Compare(a.class, b.class) < 0
	})
}
