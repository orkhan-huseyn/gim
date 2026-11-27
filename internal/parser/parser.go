// Package parser builds the Gim syntax tree from tokens. It is a
// recursive-descent parser for docs/grammar.md.
package parser

import (
	"fmt"

	"github.com/orkhan-huseyn/gim/internal/ast"
	"github.com/orkhan-huseyn/gim/internal/lexer"
)

type parser struct {
	file string
	toks []lexer.Token
	i    int
}

// ParseExpr parses one expression, for tests and tools.
func ParseExpr(src string) (x ast.Expr, err error) {
	p, err := newParser("expr", []byte(src))
	if err != nil {
		return nil, err
	}
	defer catch(&err)
	x = p.expr()
	p.got(lexer.Newline)
	p.expectEOF()
	return x, nil
}

func newParser(file string, src []byte) (*parser, error) {
	toks, err := lexer.Lex(file, src)
	if err != nil {
		return nil, err
	}
	return &parser{file: file, toks: toks}, nil
}

// catch turns a parse error panic into an error result.
func catch(err *error) {
	if r := recover(); r != nil {
		e, ok := r.(*lexer.Error)
		if !ok {
			panic(r)
		}
		*err = e
	}
}

func (p *parser) errorf(t lexer.Token, format string, args ...any) {
	panic(&lexer.Error{File: p.file, Line: t.Line, Col: t.Col, Msg: fmt.Sprintf(format, args...)})
}

func (p *parser) tok() lexer.Token { return p.toks[p.i] }

func (p *parser) peek(n int) lexer.Token {
	if p.i+n < len(p.toks) {
		return p.toks[p.i+n]
	}
	return p.toks[len(p.toks)-1] // EOF
}

func (p *parser) next() lexer.Token {
	t := p.tok()
	if t.Kind != lexer.EOF {
		p.i++
	}
	return t
}

func (p *parser) pos() ast.Pos { return pos(p.tok()) }

func pos(t lexer.Token) ast.Pos { return ast.Pos{Line: t.Line, Col: t.Col} }

// isOp reports whether t is the operator or keyword text.
func isOp(t lexer.Token, text string) bool {
	return (t.Kind == lexer.Op || t.Kind == lexer.Keyword) && t.Text == text
}

// is reports whether the current token is the operator or keyword text.
func (p *parser) is(text string) bool { return isOp(p.tok(), text) }

// got consumes the current token if it is the operator or keyword text, or
// the token kind.
func (p *parser) got(want any) bool {
	t := p.tok()
	switch w := want.(type) {
	case string:
		if !isOp(t, w) {
			return false
		}
	case lexer.Kind:
		if t.Kind != w {
			return false
		}
	}
	p.next()
	return true
}

// expect consumes the operator or keyword text, or reports an error.
func (p *parser) expect(text string) lexer.Token {
	if !p.is(text) {
		p.errorf(p.tok(), "expected %s, found %s", text, describe(p.tok()))
	}
	return p.next()
}

func (p *parser) expectEOF() {
	if p.tok().Kind != lexer.EOF {
		p.errorf(p.tok(), "unexpected %s", describe(p.tok()))
	}
}

func (p *parser) ident() *ast.Ident {
	t := p.tok()
	if t.Kind != lexer.Ident {
		p.errorf(t, "expected name, found %s", describe(t))
	}
	p.next()
	return &ast.Ident{Pos: pos(t), Name: t.Text}
}

// describe names a token in error messages.
func describe(t lexer.Token) string {
	switch t.Kind {
	case lexer.Newline:
		return "newline"
	case lexer.Indent:
		return "indent"
	case lexer.Dedent:
		return "dedent"
	case lexer.EOF:
		return "end of file"
	}
	return fmt.Sprintf("%q", t.Text)
}
