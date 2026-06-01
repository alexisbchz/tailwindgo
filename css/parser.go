package css

import (
	"fmt"
	"strings"
)

// ParseError reports a syntax error with its byte offset.
type ParseError struct {
	Offset  int
	Message string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("css: %s (at byte %d)", e.Message, e.Offset)
}

// Parse turns a CSS string into an AST. It never panics; malformed input
// returns a *ParseError.
func Parse(input string) (*AST, error) {
	p := &parser{src: input}
	nodes, err := p.parseNodes(true)
	if err != nil {
		return nil, err
	}
	return &AST{Nodes: nodes}, nil
}

type parser struct {
	src string
	pos int
}

// parseNodes parses a sequence of nodes until EOF (if top) or a closing '}'.
func (p *parser) parseNodes(top bool) ([]Node, error) {
	var nodes []Node
	bufStart := p.pos
	var buf strings.Builder

	flushBuffer := func() { buf.Reset(); bufStart = p.pos }

	for p.pos < len(p.src) {
		ch := p.src[p.pos]

		switch ch {
		case '/':
			// Possible comment.
			if p.pos+1 < len(p.src) && p.src[p.pos+1] == '*' {
				cm, err := p.readComment()
				if err != nil {
					return nil, err
				}
				// Only attach standalone comments when buffer is whitespace-only.
				if strings.TrimSpace(buf.String()) == "" {
					nodes = append(nodes, cm)
					flushBuffer()
				}
				continue
			}
			buf.WriteByte(ch)
			p.pos++

		case '"', '\'':
			s, err := p.readString()
			if err != nil {
				return nil, err
			}
			buf.WriteString(s)

		case '(', '[':
			// Read a balanced group verbatim so ';' / '{' inside don't split.
			g, err := p.readGroup()
			if err != nil {
				return nil, err
			}
			buf.WriteString(g)

		case '\\':
			// Escape: keep next byte literally.
			buf.WriteByte(ch)
			p.pos++
			if p.pos < len(p.src) {
				buf.WriteByte(p.src[p.pos])
				p.pos++
			}

		case '{':
			prelude := strings.TrimSpace(buf.String())
			p.pos++ // consume '{'
			children, err := p.parseNodes(false)
			if err != nil {
				return nil, err
			}
			node := p.makeBlock(prelude, children, bufStart)
			nodes = append(nodes, node)
			flushBuffer()

		case '}':
			if top {
				return nil, &ParseError{Offset: p.pos, Message: "unexpected '}'"}
			}
			p.pos++ // consume '}'
			if d := p.makeDeclOrStmt(buf.String(), bufStart); d != nil {
				nodes = append(nodes, d)
			}
			return nodes, nil

		case ';':
			p.pos++ // consume ';'
			if d := p.makeDeclOrStmt(buf.String(), bufStart); d != nil {
				nodes = append(nodes, d)
			}
			flushBuffer()

		default:
			buf.WriteByte(ch)
			p.pos++
		}
	}

	if !top {
		return nil, &ParseError{Offset: p.pos, Message: "unexpected end of input: missing '}'"}
	}
	// Trailing declaration without semicolon at EOF.
	if d := p.makeDeclOrStmt(buf.String(), bufStart); d != nil {
		nodes = append(nodes, d)
	}
	return nodes, nil
}

// makeBlock builds a StyleRule or block AtRule from a prelude.
func (p *parser) makeBlock(prelude string, children []Node, start int) Node {
	if strings.HasPrefix(prelude, "@") {
		name, params := splitAtRule(prelude)
		return &AtRule{Name: name, Params: params, Nodes: children, Block: true, Sp: Span{start, p.pos}}
	}
	return &StyleRule{Selector: normalizeSelector(prelude), Nodes: children, Sp: Span{start, p.pos}}
}

// makeDeclOrStmt builds a Declaration, a statement AtRule, or nil for empties.
func (p *parser) makeDeclOrStmt(raw string, start int) Node {
	s := strings.TrimSpace(raw)
	if s == "" {
		return nil
	}
	if strings.HasPrefix(s, "@") {
		name, params := splitAtRule(s)
		return &AtRule{Name: name, Params: params, Block: false, Sp: Span{start, p.pos}}
	}
	// Declaration: split on first top-level ':'.
	prop, val, ok := splitDeclaration(s)
	if !ok {
		// Not a valid declaration; keep as a raw declaration with empty value.
		return &Declaration{Property: s, Sp: Span{start, p.pos}}
	}
	important := false
	if idx := strings.LastIndex(strings.ToLower(val), "!important"); idx >= 0 &&
		strings.TrimSpace(val[idx+len("!important"):]) == "" {
		important = true
		val = strings.TrimSpace(val[:idx])
	}
	return &Declaration{Property: prop, Value: val, Important: important, Sp: Span{start, p.pos}}
}

// readComment consumes a /* ... */ comment (pos at '/').
func (p *parser) readComment() (*Comment, error) {
	start := p.pos
	p.pos += 2 // skip /*
	for p.pos < len(p.src) {
		if p.src[p.pos] == '*' && p.pos+1 < len(p.src) && p.src[p.pos+1] == '/' {
			text := p.src[start+2 : p.pos]
			p.pos += 2
			return &Comment{Text: text, Sp: Span{start, p.pos}}, nil
		}
		p.pos++
	}
	return nil, &ParseError{Offset: start, Message: "unterminated comment"}
}

// readString consumes a quoted string (pos at quote) and returns it verbatim.
func (p *parser) readString() (string, error) {
	start := p.pos
	quote := p.src[p.pos]
	p.pos++
	for p.pos < len(p.src) {
		ch := p.src[p.pos]
		if ch == '\\' {
			p.pos += 2
			continue
		}
		if ch == quote {
			p.pos++
			return p.src[start:p.pos], nil
		}
		p.pos++
	}
	return "", &ParseError{Offset: start, Message: "unterminated string"}
}

// readGroup consumes a balanced (...) or [...] verbatim (pos at opener).
func (p *parser) readGroup() (string, error) {
	start := p.pos
	open := p.src[p.pos]
	close := byte(')')
	if open == '[' {
		close = ']'
	}
	depth := 0
	for p.pos < len(p.src) {
		ch := p.src[p.pos]
		switch ch {
		case '"', '\'':
			if _, err := p.readString(); err != nil {
				return "", err
			}
			continue
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				p.pos++
				return p.src[start:p.pos], nil
			}
		case '\\':
			p.pos++
		}
		p.pos++
	}
	return "", &ParseError{Offset: start, Message: "unbalanced group"}
}

// splitAtRule splits "@name params" into name (no @) and params.
func splitAtRule(s string) (name, params string) {
	s = strings.TrimPrefix(s, "@")
	i := 0
	for i < len(s) && !isWhitespace(s[i]) {
		i++
	}
	name = s[:i]
	params = strings.TrimSpace(s[i:])
	return name, params
}

// splitDeclaration splits on the first top-level ':' (custom props start with --).
func splitDeclaration(s string) (prop, val string, ok bool) {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(', '[':
			depth++
		case ')', ']':
			depth--
		case ':':
			if depth == 0 {
				return strings.TrimSpace(s[:i]), strings.TrimSpace(s[i+1:]), true
			}
		}
	}
	return "", "", false
}

// normalizeSelector collapses internal whitespace runs in a selector prelude.
func normalizeSelector(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func isWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}
