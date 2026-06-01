// Command tailwind is a minimal CLI for the Go Tailwind engine. It scans
// content files for class candidates, compiles an input stylesheet, and writes
// the generated CSS.
//
// Usage:
//
//	tailwind -i input.css -o output.css --content ./src [--minify]
//	tailwind -i input.css --content ./src            # write to stdout
//	echo "@tailwind utilities;" | tailwind --content ./src
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/alexisbchz/tailwindgo/compiler"
	"github.com/alexisbchz/tailwindgo/css"
	"github.com/alexisbchz/tailwindgo/scanner"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "tailwind: "+err.Error())
		os.Exit(1)
	}
}

type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }
func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	fs := flag.NewFlagSet("tailwind", flag.ContinueOnError)
	var (
		input   = fs.String("i", "", "input CSS file (default: stdin)")
		output  = fs.String("o", "", "output CSS file (default: stdout)")
		minify  = fs.Bool("minify", false, "minify output")
		content multiFlag
	)
	fs.Var(&content, "content", "content root to scan (repeatable)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	// Read input CSS.
	var inputCSS string
	if *input == "" || *input == "-" {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return err
		}
		inputCSS = string(data)
	} else {
		data, err := os.ReadFile(*input)
		if err != nil {
			return err
		}
		inputCSS = string(data)
	}
	if strings.TrimSpace(inputCSS) == "" {
		// Default entrypoint.
		inputCSS = "@tailwind utilities;\n"
	}

	// Scan content for candidates.
	var classes []string
	if len(content) > 0 {
		toks, err := scanner.New().Scan(content)
		if err != nil {
			return err
		}
		classes = toks
	}

	// Compile.
	c, err := compiler.New(inputCSS)
	if err != nil {
		return err
	}
	c.Add(classes...)

	opt := css.DefaultPrintOptions()
	if *minify {
		opt = css.MinifyOptions()
	}
	out, err := c.BuildCSS(opt)
	if err != nil {
		return err
	}

	// Write output.
	if *output == "" || *output == "-" {
		_, err = io.WriteString(stdout, out)
		return err
	}
	return os.WriteFile(*output, []byte(out), 0o644)
}
