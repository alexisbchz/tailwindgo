# tailwindgo

Tailwind CSS, rewritten in Go.

One binary scans your files and builds your CSS. No Node, no npm, nothing to install
alongside it. You can also import it as a library and compile CSS straight from Go.

It produces the same CSS as real Tailwind. Every one of the 1,447 test cases is checked
against the actual `tailwindcss` v4.3.0 npm package, and they all pass.

## Install

```sh
go install github.com/alexisbchz/tailwindgo/cmd/tailwind@latest
```

Or build it from a clone:

```sh
go build -o tailwind ./cmd/tailwind
```

## From the terminal

Point it at your templates and an input file, and it writes the CSS:

```sh
tailwind -i input.css -o output.css --content ./src
```

Your input file is usually one line:

```css
@tailwind utilities;
```

Add `--minify` for production. You can also pipe through stdin and stdout:

```sh
echo "@tailwind utilities;" | tailwind --content ./src
```

## From Go

```go
import "github.com/alexisbchz/tailwindgo"

out, _ := tailwind.Compile("@tailwind utilities;", []string{"flex", "p-4", "hover:bg-red-500"})
```

Build incrementally when you have a lot of classes:

```go
c, _ := compiler.New("@tailwind utilities;")
c.Add(scanner.New().Scan([]string{"./src"})) // class names found in your files
css, _ := c.Build()
```

Every package stands on its own, so you can reach for just one piece:

```go
ast, _  := css.Parse(".a { color: red }")        // a CSS parser
cand, _ := candidate.Parse("md:hover:bg-red-500/50", resolver) // a class parser
toks    := scanner.ExtractFromString(`class="flex p-4"`)       // a class scanner
th      := theme.Default()                        // the real default theme
```

## What's inside

| Package | Job |
| --- | --- |
| `css` | CSS tokenizer, AST, printer, class-name escaping. No dependencies. |
| `candidate` | Turn a class string into structured data: variants, value, modifier. |
| `theme` | The default theme (the real `theme.css`), namespaces, `@theme`. |
| `utilities` | The utility registry and the built-in utilities. |
| `variants` | The variant registry: pseudo, responsive, group/peer, has, aria, data, and more. |
| `design` | Ties theme, utilities, and variants together. Caches parsed classes. |
| `compiler` | The pipeline: `@theme`, `@apply`, `@tailwind`, sorting, output. |
| `scanner` | Reads your source files and pulls out class names. |
| `cmd/tailwind` | The command line tool. |

## Matching real Tailwind

The output follows Tailwind v4's modern shape:

- Nested rules with `&`, not flattened selectors.
- `hover:` carries the `(hover: hover)` media guard.
- `group-*` and `peer-*` use the `:is(:where(.group) ...)` form.
- Color opacity emits an srgb value plus a nested `@supports` with the oklab version.
- Only the theme variables you actually use land in `:root`.

A test reads a list of classes, compiles each one with both this engine and the real
`tailwindcss` package, and compares them. The comparison is by meaning, not by exact
text: nesting is flattened and equivalent media syntax is treated as equal, so a real
difference shows up while harmless formatting does not.

The list of classes lives in `internal/conformance/testdata/conformance.json`, captured
from `tailwindcss` v4.3.0. To widen coverage, add classes to that corpus and any gap
becomes a failing test that tells you exactly what to build next.

## What it does not do yet

- It matches Tailwind's compiler output, not the separate minifier pass that ships in the
  npm tooling. So you get `calc(1 / 2 * 100%)` where the minifier would fold it to `50%`.
- No source maps, no v3 config compatibility, no PostCSS or Vite plugins.
- The utility and variant set is wide but not yet complete.

## Develop

```sh
go test ./...        # run everything
go test -race ./...  # race detector
go vet ./...
```

## License

MIT. See [LICENSE](LICENSE).
