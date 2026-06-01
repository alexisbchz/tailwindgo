package css

import "strings"

// EscapeClassName escapes a Tailwind class string for use in a CSS selector,
// following CSS identifier escaping rules for the common punctuation Tailwind
// produces (':', '/', '[', ']', '.', '%', '!', '(', ')', ',', '#', '@', etc.).
//
// Example: "hover:bg-red-500/50" -> "hover\\:bg-red-500\\/50".
func EscapeClassName(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c == '-', c == '_':
			b.WriteByte(c)
		case c >= '0' && c <= '9':
			// A leading digit must be escaped as a unicode code point.
			if i == 0 {
				b.WriteString("\\3")
				b.WriteByte(c)
				b.WriteByte(' ')
			} else {
				b.WriteByte(c)
			}
		default:
			// Escape any other (ASCII punctuation) character with a backslash.
			b.WriteByte('\\')
			b.WriteByte(c)
		}
	}
	return b.String()
}
