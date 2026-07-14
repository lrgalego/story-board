// Package play evaluates restricted templ-usage snippets so the docs
// playground can render what users type. Structure (@-blocks, children,
// comments, text) is handled by a small scanner here; argument lists are
// handed verbatim to go/parser for exact Go literal semantics (eval.go).
//
// Grammar:
//
//	snippet  := { node }
//	node     := comment | block | text
//	comment  := "//" …EOL            — only at the start of a line
//	block    := "@components.Name(" args ")" [ "{" { node } "}" ]
//	text     := anything else        — sanitized inert markup / plain text
//
// Interpreted "..." strings only (backquotes rejected inside args), and
// raw '{' / '}' are not allowed in text — matching templ's own rules.
package play

import (
	"fmt"
	"strings"
)

// Limits keep user input bounded. They are generous for documentation
// snippets and tiny for abuse.
const (
	maxSrcBytes = 8 << 10
	maxBlocks   = 200
	maxDepth    = 8
)

type node interface{ pos() int }

type blockNode struct {
	name     string // component name, e.g. "Button"
	rawArgs  string // verbatim argument list (no surrounding parens)
	argsOff  int    // byte offset of rawArgs within the snippet
	children []node
	off      int // byte offset of the '@'
}

type textNode struct {
	text string
	off  int
}

func (b blockNode) pos() int { return b.off }
func (t textNode) pos() int  { return t.off }

// Error is a user-facing snippet error with 1-based position info.
type Error struct {
	Msg  string
	Line int
	Col  int
}

func (e *Error) Error() string {
	if e.Line > 0 {
		return fmt.Sprintf("line %d:%d: %s", e.Line, e.Col, e.Msg)
	}
	return e.Msg
}

// lineCol converts a byte offset in src to 1-based line and column.
func lineCol(src string, off int) (int, int) {
	if off > len(src) {
		off = len(src)
	}
	line := 1 + strings.Count(src[:off], "\n")
	col := off - strings.LastIndex(src[:off], "\n")
	return line, col
}

func errAt(src string, off int, format string, args ...any) *Error {
	l, c := lineCol(src, off)
	return &Error{Msg: fmt.Sprintf(format, args...), Line: l, Col: c}
}

type snipScanner struct {
	src    string
	pos    int
	blocks int
}

// scan parses the whole snippet into a node list.
func scan(src string) ([]node, *Error) {
	if len(src) > maxSrcBytes {
		return nil, &Error{Msg: fmt.Sprintf("snippet too large (max %d bytes)", maxSrcBytes)}
	}
	s := &snipScanner{src: src}
	nodes, err := s.nodes(0)
	if err != nil {
		return nil, err
	}
	if s.pos < len(src) {
		// Only a stray '}' can stop nodes() early at depth 0.
		return nil, errAt(src, s.pos, "unexpected '}'")
	}
	return nodes, nil
}

// nodes consumes nodes until end of input or, at depth > 0, a closing
// '}' (which is consumed by the caller's block handler).
func (s *snipScanner) nodes(depth int) ([]node, *Error) {
	if depth > maxDepth {
		return nil, errAt(s.src, s.pos, "nesting too deep (max %d levels)", maxDepth)
	}
	var out []node
	var text strings.Builder
	textStart := -1

	flush := func() {
		if t := strings.TrimSpace(text.String()); t != "" {
			out = append(out, textNode{text: t, off: textStart})
		}
		text.Reset()
		textStart = -1
	}

	for s.pos < len(s.src) {
		c := s.src[s.pos]

		// Comments: only when '//' begins a line (ignoring indentation),
		// so URLs inside text ("https://…") are untouched.
		if c == '/' && s.pos+1 < len(s.src) && s.src[s.pos+1] == '/' && s.atLineStart() {
			flush()
			for s.pos < len(s.src) && s.src[s.pos] != '\n' {
				s.pos++
			}
			continue
		}

		// '@' starts a block only when followed by "components.".
		if c == '@' && strings.HasPrefix(s.src[s.pos:], "@components.") {
			flush()
			b, err := s.block(depth)
			if err != nil {
				return nil, err
			}
			out = append(out, b)
			continue
		}

		if c == '}' {
			if depth > 0 {
				flush()
				return out, nil // caller consumes the '}'
			}
			flush()
			return out, nil // scan() reports the stray '}'
		}

		if c == '{' {
			return nil, errAt(s.src, s.pos, "unexpected '{' in text — children blocks only follow a component call")
		}

		if textStart == -1 {
			textStart = s.pos
		}
		text.WriteByte(c)
		s.pos++
	}
	flush()
	return out, nil
}

// atLineStart reports whether only whitespace precedes s.pos on its line.
func (s *snipScanner) atLineStart() bool {
	for i := s.pos - 1; i >= 0; i-- {
		switch s.src[i] {
		case '\n':
			return true
		case ' ', '\t', '\r':
			continue
		default:
			return false
		}
	}
	return true
}

// block parses "@components.Name(args)" plus an optional children block.
func (s *snipScanner) block(depth int) (blockNode, *Error) {
	s.blocks++
	if s.blocks > maxBlocks {
		return blockNode{}, errAt(s.src, s.pos, "too many component calls (max %d)", maxBlocks)
	}
	start := s.pos
	s.pos += len("@components.")

	nameStart := s.pos
	for s.pos < len(s.src) && (isIdent(s.src[s.pos])) {
		s.pos++
	}
	name := s.src[nameStart:s.pos]
	if name == "" {
		return blockNode{}, errAt(s.src, s.pos, "expected a component name after '@components.'")
	}
	if s.pos >= len(s.src) || s.src[s.pos] != '(' {
		return blockNode{}, errAt(s.src, s.pos, "expected '(' after '@components.%s'", name)
	}
	s.pos++ // consume '('

	argsOff := s.pos
	rawArgs, err := s.rawArgs(name)
	if err != nil {
		return blockNode{}, err
	}

	b := blockNode{name: name, rawArgs: rawArgs, argsOff: argsOff, off: start}

	// Optional children block: '{' after whitespace on the same logical run.
	save := s.pos
	for s.pos < len(s.src) && (s.src[s.pos] == ' ' || s.src[s.pos] == '\t') {
		s.pos++
	}
	if s.pos < len(s.src) && s.src[s.pos] == '{' {
		s.pos++ // consume '{'
		children, cerr := s.nodes(depth + 1)
		if cerr != nil {
			return blockNode{}, cerr
		}
		if s.pos >= len(s.src) || s.src[s.pos] != '}' {
			return blockNode{}, errAt(s.src, start, "children block of @components.%s is never closed — missing '}'", name)
		}
		s.pos++ // consume '}'
		b.children = children
	} else {
		s.pos = save
	}
	return b, nil
}

// rawArgs consumes a balanced argument list, string- and comment-aware,
// returning everything up to (not including) the closing ')'.
func (s *snipScanner) rawArgs(name string) (string, *Error) {
	start := s.pos
	parens := 1
	for s.pos < len(s.src) {
		switch s.src[s.pos] {
		case '(':
			parens++
			s.pos++
		case ')':
			parens--
			s.pos++
			if parens == 0 {
				return s.src[start : s.pos-1], nil
			}
		case '"':
			if err := s.skipString(); err != nil {
				return "", err
			}
		case '`':
			return "", errAt(s.src, s.pos, "raw `…` strings are not supported — use interpreted \"…\" strings")
		case '/':
			if s.pos+1 < len(s.src) && s.src[s.pos+1] == '/' {
				for s.pos < len(s.src) && s.src[s.pos] != '\n' {
					s.pos++
				}
			} else if s.pos+1 < len(s.src) && s.src[s.pos+1] == '*' {
				end := strings.Index(s.src[s.pos+2:], "*/")
				if end == -1 {
					return "", errAt(s.src, s.pos, "unterminated /* comment")
				}
				s.pos += 2 + end + 2
			} else {
				s.pos++
			}
		default:
			s.pos++
		}
	}
	return "", errAt(s.src, start-1, "argument list of @components.%s is never closed — missing ')'", name)
}

// skipString consumes an interpreted string literal (opening quote at pos).
func (s *snipScanner) skipString() *Error {
	start := s.pos
	s.pos++ // opening quote
	for s.pos < len(s.src) {
		switch s.src[s.pos] {
		case '\\':
			s.pos += 2
		case '"':
			s.pos++
			return nil
		case '\n':
			return errAt(s.src, start, "string literal is never closed")
		default:
			s.pos++
		}
	}
	return errAt(s.src, start, "string literal is never closed")
}

func isIdent(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}
