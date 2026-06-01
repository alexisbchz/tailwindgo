// Package scanner extracts Tailwind class-name candidates from source files.
// It is a pure-Go replacement for the Rust "oxide" scanner.
//
// Extraction is intentionally permissive: it yields every class-like token it
// finds. The compiler validates candidates, so over-extraction is harmless and
// far cheaper than trying to perfectly parse every host language.
package scanner

// ExtractFromString returns the unique candidate strings found in content, in
// order of first appearance.
func ExtractFromString(content string) []string {
	var out []string
	seen := make(map[string]struct{})
	emit := func(tok string) {
		if tok == "" {
			return
		}
		if _, ok := seen[tok]; ok {
			return
		}
		seen[tok] = struct{}{}
		out = append(out, tok)
	}

	i, n := 0, len(content)
	for i < n {
		c := content[i]
		if !isStart(c) {
			i++
			continue
		}
		// Consume a candidate token, tracking bracket depth so arbitrary
		// values like [&>*] or [color:red] are kept whole.
		start := i
		depth := 0
		for i < n {
			ch := content[i]
			if ch == '[' || ch == '(' {
				depth++
				i++
				continue
			}
			if ch == ']' || ch == ')' {
				if depth == 0 {
					break
				}
				depth--
				i++
				continue
			}
			if depth > 0 {
				// Inside brackets: anything but a hard terminator is allowed.
				if isHardStop(ch) {
					break
				}
				i++
				continue
			}
			if !isBody(ch) {
				break
			}
			i++
		}
		tok := content[start:i]
		emit(trimToken(tok))
	}
	return out
}

// isStart reports whether a candidate may begin with c.
func isStart(c byte) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') ||
		c == '-' || c == '[' || c == '!'
}

// isBody reports whether c may appear in a candidate at bracket depth 0.
func isBody(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	}
	switch c {
	case '-', '_', ':', '/', '.', '%', '!', '#', '&', '*', '@', '[', ']':
		return true
	}
	return false
}

// isHardStop terminates a token even inside brackets (quotes, newlines,
// braces). Note '<' and '>' are NOT stops: they appear in arbitrary selectors
// like [&>*] and [&<*].
func isHardStop(c byte) bool {
	switch c {
	case '\n', '\r', '\t', '"', '\'', '`', '{', '}':
		return true
	}
	return false
}

// trimToken strips trailing punctuation that is almost never part of a class
// (e.g. a class followed by '.' or ':' in prose), while preserving a trailing
// '!' (important) and bracket groups.
func trimToken(tok string) string {
	for len(tok) > 0 {
		last := tok[len(tok)-1]
		if last == '.' || last == ':' || last == '/' || last == '#' || last == '@' {
			tok = tok[:len(tok)-1]
			continue
		}
		break
	}
	// Drop tokens that are clearly not classes.
	if tok == "-" || tok == "!" || tok == "@" {
		return ""
	}
	return tok
}
