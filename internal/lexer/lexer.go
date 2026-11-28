// Package lexer turns Gim source into tokens. See docs/grammar.md §1.
package lexer

import (
	"bytes"
	"fmt"
	"go/constant"
	"go/token"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Kind is the category of a token.
type Kind int

const (
	EOF Kind = iota
	Newline
	Indent
	Dedent
	Ident
	Keyword
	Int
	Float
	String
	FString
	Char
	Op
)

var kindNames = [...]string{"EOF", "Newline", "Indent", "Dedent", "Ident", "Keyword", "Int", "Float", "String", "FString", "Char", "Op"}

func (k Kind) String() string { return kindNames[k] }

// Token is one lexical token. Text is the exact source text, including quotes
// and prefixes of strings. It is empty for Newline, Indent, Dedent and EOF.
type Token struct {
	Kind      Kind
	Text      string
	Line, Col int // 1-based; Col counts bytes
}

// Error is a lexical error at a source position.
type Error struct {
	File      string
	Line, Col int
	Msg       string
}

// Error formats e as file:line:col: msg, or file:line: msg when Col is 0
// (unknown).
func (e *Error) Error() string {
	if e.Col == 0 {
		return fmt.Sprintf("%s:%d: %s", e.File, e.Line, e.Msg)
	}
	return fmt.Sprintf("%s:%d:%d: %s", e.File, e.Line, e.Col, e.Msg)
}

var keywords = func() map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(`and as break case const continue default defer deref elif
		else enum fallthrough for from func go goto if import in interface is not or pass ref return
		select struct switch var while true false nil`) {
		m[w] = true
	}
	return m
}()

// ops lists the operators, longest first, for longest-match scanning.
var ops = strings.Fields(`//= <<= >>= &^= // << >> &^ += -= *= /= %= &= |= ^= == != <= >= := -> <-
	+ - * / % & | ^ < > = ( ) [ ] { } , : . @ ? ~`)

// mode is a block mode (open == 0) or a bracket mode (open is the bracket).
type mode struct {
	open      byte
	indents   []int // block mode: open indentation widths
	base      int   // block mode: a closure block ends at a line indented <= base; -1 for the file
	line, col int   // bracket mode: position of the opening bracket
}

type lexer struct {
	file       string
	src        []byte
	pos        int
	line       int
	lineStart  int
	lineIndent int // indentation width of the current line
	lineHasTok bool
	modes      []*mode
	toks       []Token
}

// Lex returns the tokens of src. The last token is EOF.
func Lex(file string, src []byte) (toks []Token, err error) {
	defer func() {
		if r := recover(); r != nil {
			e, ok := r.(*Error)
			if !ok {
				panic(r)
			}
			toks, err = nil, e
		}
	}()
	l := &lexer{
		file:  file,
		src:   bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n")),
		line:  1,
		modes: []*mode{{indents: []int{0}, base: -1}},
	}
	for l.startLine() {
		l.lexLine()
	}
	l.finish()
	return l.toks, nil
}

func (l *lexer) errorf(line, col int, format string, args ...any) {
	panic(&Error{l.file, line, col, fmt.Sprintf(format, args...)})
}

func (l *lexer) col() int       { return l.pos - l.lineStart + 1 }
func (l *lexer) top() *mode     { return l.modes[len(l.modes)-1] }
func (l *lexer) pop()           { l.modes = l.modes[:len(l.modes)-1] }
func (l *lexer) at(c byte) bool { return l.pos < len(l.src) && l.src[l.pos] == c }

func (l *lexer) emit(k Kind, text string, line, col int) {
	l.toks = append(l.toks, Token{k, text, line, col})
}

// newline consumes a '\n' (if any) and starts the next line.
func (l *lexer) newline() {
	if l.pos < len(l.src) {
		l.pos++
	}
	l.line++
	l.lineStart = l.pos
}

func (l *lexer) skipToEOL() {
	for l.pos < len(l.src) && l.src[l.pos] != '\n' {
		l.pos++
	}
}

// startLine skips blank and comment-only lines, then handles the indentation
// of the next line. It returns false at the end of the file.
func (l *lexer) startLine() bool {
	for {
		w := 0
		for l.at(' ') {
			l.pos++
			w++
		}
		if l.pos >= len(l.src) {
			return false
		}
		switch l.src[l.pos] {
		case '\t':
			l.errorf(l.line, l.col(), "tab in indentation; use spaces")
		case '\n', '#':
			l.skipToEOL()
			l.newline()
			continue
		}
		l.lineIndent = w
		l.indent(w)
		return true
	}
}

// indent makes Indent and Dedent tokens for a line with indentation width w.
func (l *lexer) indent(w int) {
	m := l.top()
	if m.open != 0 {
		return // inside brackets, indentation is not significant
	}
	col := w + 1
	if m.base >= 0 && w <= m.base { // the closure block ends (§1.3)
		for range m.indents {
			l.emit(Dedent, "", l.line, col)
		}
		l.pop()
		return
	}
	if n := len(m.indents); n == 0 || w > m.indents[n-1] {
		m.indents = append(m.indents, w)
		l.emit(Indent, "", l.line, col)
		return
	}
	for len(m.indents) > 0 && w < m.indents[len(m.indents)-1] {
		m.indents = m.indents[:len(m.indents)-1]
		l.emit(Dedent, "", l.line, col)
	}
	if len(m.indents) == 0 || w != m.indents[len(m.indents)-1] {
		l.errorf(l.line, col, "unindent does not match any outer indentation level")
	}
}

// lexLine makes the tokens of one logical line in block mode, or of one
// physical line in bracket mode.
func (l *lexer) lexLine() {
	l.lineHasTok = false
	for l.pos < len(l.src) && l.src[l.pos] != '\n' {
		switch l.src[l.pos] {
		case ' ', '\t':
			l.pos++
			continue
		case '#':
			l.skipToEOL()
			continue
		}
		line, col, start := l.line, l.col(), l.pos
		kind := l.scan()
		l.emit(kind, string(l.src[start:l.pos]), line, col)
		l.lineHasTok = true
	}
	l.endLine()
}

func (l *lexer) endLine() {
	if l.lineHasTok {
		if l.top().open == 0 {
			l.emit(Newline, "", l.line, l.col())
		} else if last := l.toks[len(l.toks)-1]; last.Kind == Op && (last.Text == ":" || last.Text == "->") {
			// A ':' or '->' at the end of a line inside brackets starts a
			// closure or lambda block (§1.3).
			l.emit(Newline, "", l.line, l.col())
			l.modes = append(l.modes, &mode{base: l.lineIndent})
		}
	}
	l.newline()
}

func (l *lexer) finish() {
	for i := len(l.modes) - 1; i >= 0; i-- {
		if m := l.modes[i]; m.open != 0 {
			l.errorf(m.line, m.col, "unclosed %c", m.open)
		}
	}
	for range l.top().indents[1:] {
		l.emit(Dedent, "", l.line, 1)
	}
	l.emit(EOF, "", l.line, 1)
}

func isLetter(r rune) bool { return r == '_' || unicode.IsLetter(r) }
func isDigit(c byte) bool  { return c >= '0' && c <= '9' }

// scan reads one token at l.pos and returns its kind.
func (l *lexer) scan() Kind {
	c := l.src[l.pos]
	r, _ := utf8.DecodeRune(l.src[l.pos:])
	switch {
	case isLetter(r):
		start := l.pos
		for l.pos < len(l.src) {
			r, size := utf8.DecodeRune(l.src[l.pos:])
			if !isLetter(r) && !unicode.IsDigit(r) {
				break
			}
			l.pos += size
		}
		word := string(l.src[start:l.pos])
		if l.at('"') {
			switch word {
			case "f", "e":
				return l.scanString(FString)
			case "r", "rf", "fr":
				l.errorf(l.line, start-l.lineStart+1, "Gim has no %s\"...\" strings; use `...` for a raw string", word)
			}
		}
		if keywords[word] {
			return Keyword
		}
		return Ident
	case isDigit(c) || c == '.' && l.pos+1 < len(l.src) && isDigit(l.src[l.pos+1]):
		return l.scanNumber()
	case c == '"':
		return l.scanString(String)
	case c == '\'':
		return l.scanChar()
	case c == '`':
		return l.scanBacktick()
	}
	return l.scanOp(r)
}

// scanChar scans a char literal: one character or escape in single quotes,
// as a Go rune literal.
func (l *lexer) scanChar() Kind {
	line, col, start := l.line, l.col(), l.pos
	l.pos++
	for !l.at('\'') {
		if l.pos >= len(l.src) || l.at('\n') {
			l.errorf(line, col, "unterminated char literal")
		}
		if l.at('\\') && l.pos+1 < len(l.src) && l.src[l.pos+1] != '\n' {
			l.pos++
		}
		l.pos++
	}
	l.pos++
	text := string(l.src[start:l.pos])
	if s, err := strconv.Unquote(text); err != nil || utf8.RuneCountInString(s) != 1 {
		l.errorf(line, col, "invalid char literal %s; a char holds one character, use \"...\" for a string", text)
	}
	return Char
}

// scanString scans a one-line "..." string.
func (l *lexer) scanString(kind Kind) Kind {
	line, col := l.line, l.col()
	if bytes.HasPrefix(l.src[l.pos:], []byte(`"""`)) {
		l.errorf(line, col, "Gim has no triple-quoted strings; use `...` for a multi-line string")
	}
	l.pos++
	for {
		if l.pos >= len(l.src) || l.at('\n') {
			l.errorf(line, col, "unterminated string")
		}
		switch {
		case l.at('\\') && l.pos+1 < len(l.src) && l.src[l.pos+1] != '\n':
			l.pos += 2
		case l.at('"'):
			l.pos++
			return kind
		default:
			l.pos++
		}
	}
}

// scanBacktick scans a `...` string. As in Go, it is raw and can span lines.
func (l *lexer) scanBacktick() Kind {
	line, col := l.line, l.col()
	l.pos++
	for !l.at('`') {
		switch {
		case l.pos >= len(l.src):
			l.errorf(line, col, "unterminated string")
		case l.at('\n'):
			l.newline()
		default:
			l.pos++
		}
	}
	l.pos++
	return String
}

func (l *lexer) scanNumber() Kind {
	line, col, start := l.line, l.col(), l.pos
	hex := l.at('0') && l.pos+1 < len(l.src) && l.src[l.pos+1]|0x20 == 'x'
	for l.pos < len(l.src) {
		c := l.src[l.pos]
		exp := c|0x20 == 'p' || !hex && c|0x20 == 'e'
		if exp && l.pos+1 < len(l.src) && (l.src[l.pos+1] == '+' || l.src[l.pos+1] == '-') {
			l.pos += 2
			continue
		}
		if !(isDigit(c) || c|0x20 >= 'a' && c|0x20 <= 'z' || c == '_' || c == '.') {
			break
		}
		l.pos++
	}
	text := string(l.src[start:l.pos])
	kind, tok := Int, token.INT
	if strings.ContainsAny(text, ".pP") || !hex && strings.ContainsAny(text, "eE") {
		kind, tok = Float, token.FLOAT
	}
	if constant.MakeFromLiteral(text, tok, 0).Kind() == constant.Unknown {
		l.errorf(line, col, "invalid number %q", text)
	}
	if kind == Int && len(text) > 1 && text[0] == '0' && (isDigit(text[1]) || text[1] == '_') {
		l.errorf(line, col, "invalid number %q: use 0o for octal", text)
	}
	return kind
}

func (l *lexer) scanOp(r rune) Kind {
	line, col := l.line, l.col()
	rest := string(l.src[l.pos:min(l.pos+3, len(l.src))])
	for _, op := range ops {
		if !strings.HasPrefix(rest, op) {
			continue
		}
		l.pos += len(op)
		switch op {
		case "(", "[", "{":
			l.modes = append(l.modes, &mode{open: op[0], line: line, col: col})
		case ")", "]", "}":
			if m := l.top(); m.open == 0 || ")]}"[strings.IndexByte("([{", m.open)] != op[0] {
				l.errorf(line, col, "unexpected %s", op)
			}
			l.pop()
		}
		return Op
	}
	l.errorf(line, col, "unexpected character %q", r)
	return 0
}
