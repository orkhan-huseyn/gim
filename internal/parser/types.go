package parser

import "github.com/orkhan-huseyn/pun/internal/ast"

// typ parses a Type (docs/grammar.md §4).
func (p *parser) typ() ast.Expr {
	switch {
	case p.is("func"):
		return p.funcType()
	case p.is("ref"):
		t := p.next()
		return &ast.UnaryExpr{Pos: pos(t), Op: "ref", X: p.typ()}
	case p.got("("):
		t := p.typ()
		p.expect(")")
		return t
	}
	var t ast.Expr = p.ident()
	if p.is(".") {
		ps := p.pos()
		p.next()
		t = &ast.SelectorExpr{Pos: ps, X: t, Sel: p.ident()}
	}
	if p.is("[") {
		ix := &ast.IndexExpr{Pos: p.pos(), X: t}
		p.next()
		ix.Indices = append(ix.Indices, p.typeArg())
		for p.got(",") && !p.is("]") {
			ix.Indices = append(ix.Indices, p.typeArg())
		}
		p.expect("]")
		t = ix
	}
	return t
}

// typeArg parses a TypeArg. Apart from function types, types have the same
// syntax as expressions, so an expression parser is enough for the rest.
func (p *parser) typeArg() ast.Expr {
	if p.is("func") {
		return p.funcType()
	}
	return p.expr()
}

// funcType parses func(T1, *T2) -> R.
func (p *parser) funcType() ast.Expr {
	f := &ast.FuncType{Pos: p.pos()}
	p.expect("func")
	p.expect("(")
	for !p.is(")") {
		if p.is("*") {
			ps := p.pos()
			p.next()
			f.Params = append(f.Params, &ast.StarExpr{Pos: ps, X: p.typ()})
		} else {
			f.Params = append(f.Params, p.typ())
		}
		if !p.got(",") {
			break
		}
	}
	p.expect(")")
	if p.got("->") {
		f.Results = p.result()
	}
	return f
}

// result parses a Result: one type, or a parenthesized list of types.
func (p *parser) result() []ast.Expr {
	if !p.got("(") {
		return []ast.Expr{p.typ()}
	}
	var ts []ast.Expr
	for !p.is(")") {
		ts = append(ts, p.typ())
		if !p.got(",") {
			break
		}
	}
	p.expect(")")
	return ts
}
