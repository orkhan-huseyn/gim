package parser

import (
	"github.com/orkhan-huseyn/gim/internal/ast"
	"github.com/orkhan-huseyn/gim/internal/lexer"
)

// atLambda reports whether a lambda starts at the current token: a name
// followed by "->", or a parenthesized list followed by "->" (§6.5).
func (p *parser) atLambda() bool {
	t := p.tok()
	if t.Kind == lexer.Ident {
		return isOp(p.peek(1), "->")
	}
	if !isOp(t, "(") {
		return false
	}
	depth := 0
	for n := 0; ; n++ {
		t := p.peek(n)
		switch {
		case t.Kind == lexer.EOF:
			return false
		case isOp(t, "(") || isOp(t, "[") || isOp(t, "{"):
			depth++
		case isOp(t, ")") || isOp(t, "]") || isOp(t, "}"):
			if depth--; depth == 0 {
				return isOp(p.peek(n+1), "->")
			}
		}
	}
}

func (p *parser) lambda() ast.Expr {
	l := &ast.Lambda{Pos: p.pos()}
	if p.tok().Kind == lexer.Ident {
		name := p.ident()
		l.Params = []*ast.Param{{Pos: name.Pos, Name: name}}
	} else {
		p.expect("(")
		for !p.is(")") {
			name := p.ident()
			prm := &ast.Param{Pos: name.Pos, Name: name}
			if p.got(":") {
				prm.Type = p.typ()
			}
			l.Params = append(l.Params, prm)
			if !p.got(",") {
				break
			}
		}
		p.expect(")")
	}
	p.expect("->")
	l.Body = p.expr()
	return l
}
