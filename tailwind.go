// Package tailwind is a from-scratch Go implementation of the Tailwind CSS
// engine. This top-level package is a thin convenience facade over the compiler;
// the subpackages (css, candidate, theme, utilities, variants, design, compiler,
// scanner) are each usable on their own.
package tailwind

import (
	"github.com/alexisbchz/tailwindgo/compiler"
	"github.com/alexisbchz/tailwindgo/css"
)

// Compile compiles the given input CSS together with a set of utility classes
// and returns the generated stylesheet.
//
//	out, err := tailwind.Compile("@tailwind utilities;", []string{"flex", "p-4"})
func Compile(input string, classes []string) (string, error) {
	c, err := compiler.New(input)
	if err != nil {
		return "", err
	}
	c.Add(classes...)
	return c.Build()
}

// CompileMinified is like Compile but returns minified CSS.
func CompileMinified(input string, classes []string) (string, error) {
	c, err := compiler.New(input)
	if err != nil {
		return "", err
	}
	c.Add(classes...)
	return c.BuildCSS(css.MinifyOptions())
}
