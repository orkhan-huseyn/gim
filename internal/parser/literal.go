package parser

import (
	"github.com/orkhan-huseyn/pun/internal/ast"
)

func (p *parser) listLit() ast.Expr {
	ps := p.pos()
	p.expect("[")
	if p.got("]") {
		return &ast.ListLit{Pos: ps}
	}
	first := p.expr()
	if p.is("for") {
		c := &ast.ListComp{Pos: ps, Elt: first, Clauses: p.compClauses()}
		p.expect("]")
		return c
	}
	l := &ast.ListLit{Pos: ps, Elts: []ast.Expr{first}}
	for p.got(",") && !p.is("]") {
		l.Elts = append(l.Elts, p.expr())
	}
	p.expect("]")
	return l
}

func (p *parser) dictLit() ast.Expr {
	ps := p.pos()
	p.expect("{")
	if p.got("}") {
		return &ast.DictLit{Pos: ps}
	}
	k := p.expr()
	if !p.is(":") {
		return p.setLit(ps, k)
	}
	p.expect(":")
	v := p.expr()
	if p.is("for") {
		c := &ast.DictComp{Pos: ps, Key: k, Value: v, Clauses: p.compClauses()}
		p.expect("}")
		return c
	}
	d := &ast.DictLit{Pos: ps, Keys: []ast.Expr{k}, Values: []ast.Expr{v}}
	for p.got(",") && !p.is("}") {
		d.Keys = append(d.Keys, p.expr())
		p.expect(":")
		d.Values = append(d.Values, p.expr())
	}
	p.expect("}")
	return d
}

// setLit parses the rest of {a, b} or {x for ...} after the first element.
func (p *parser) setLit(ps ast.Pos, first ast.Expr) ast.Expr {
	if p.is("for") {
		c := &ast.SetComp{Pos: ps, Elt: first, Clauses: p.compClauses()}
		p.expect("}")
		return c
	}
	s := &ast.SetLit{Pos: ps, Elts: []ast.Expr{first}}
	for p.got(",") && !p.is("}") {
		s.Elts = append(s.Elts, p.expr())
	}
	p.expect("}")
	return s
}

// compClauses parses "for ... in ..." and "if ..." clauses. The first is a for.
func (p *parser) compClauses() []*ast.Comp {
	var cs []*ast.Comp
	for p.is("for") || len(cs) > 0 && p.is("if") {
		c := &ast.Comp{Pos: p.pos()}
		if p.got("for") {
			c.Targets = p.forTargets()
			p.expect("in")
		} else {
			p.next()
		}
		c.X = p.binary(orLevel)
		cs = append(cs, c)
	}
	return cs
}

// forTargets parses identifier [ "," identifier ].
func (p *parser) forTargets() []*ast.Ident {
	ids := []*ast.Ident{p.ident()}
	if p.got(",") {
		ids = append(ids, p.ident())
	}
	return ids
}
