package parser

import (
	"strings"

	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/lexer"
)

// Binary precedence levels, lowest first (docs/grammar.md §6.1). The "not"
// level has the unary not. Unary - + ^ and primary expressions come after the
// last level.
var levels = [][]string{
	{"or"},
	{"and"},
	{"not"},
	{"==", "!=", "<", "<=", ">", ">=", "in", "not in", "is", "is not"},
	{"|"},
	{"^"},
	{"&", "&^"},
	{"<<", ">>"},
	{"+", "-"},
	{"*", "/", "%"},
}

const (
	orLevel     = 0
	notLevel    = 2
	cmpLevel    = 3
	bitXorLevel = 5
)

// expr parses an Expression: a lambda or an OrExpr.
func (p *parser) expr() ast.Expr {
	if p.atLambda() {
		return p.lambda()
	}
	return p.binary(orLevel)
}

func (p *parser) binary(level int) ast.Expr {
	if level == len(levels) {
		return p.typeAssert()
	}
	if level == notLevel {
		if p.is("not") {
			t := p.next()
			return &ast.UnaryExpr{Pos: pos(t), Op: "not", X: p.binary(level)}
		}
		return p.binary(level + 1)
	}
	x := p.binary(level + 1)
	for {
		op := p.binOp(level)
		if op == "" {
			return x
		}
		t := p.tok()
		p.i += strings.Count(op, " ") + 1
		x = &ast.BinaryExpr{Pos: pos(t), Op: op, X: x, Y: p.binary(level + 1)}
		if level == cmpLevel {
			if p.binOp(level) != "" {
				p.errorf(p.tok(), "comparisons cannot be chained; use and")
			}
			return x
		}
	}
}

// binOp returns the operator of the level at the current token, or "".
func (p *parser) binOp(level int) string {
	t := p.tok()
	if level == cmpLevel {
		switch {
		case isOp(t, "not") && isOp(p.peek(1), "in"):
			return "not in"
		case isOp(t, "is") && isOp(p.peek(1), "not"):
			return "is not"
		}
	}
	for _, op := range levels[level] {
		if isOp(t, op) {
			return op
		}
	}
	return ""
}

// typeAssert parses Unary { ( "as" | "as?" ) Type }.
func (p *parser) typeAssert() ast.Expr {
	x := p.unary()
	for p.is("as") {
		t := p.next()
		a := &ast.TypeAssertExpr{Pos: pos(t), X: x}
		if q := p.tok(); isOp(q, "?") && q.Line == t.Line && q.Col == t.Col+2 {
			p.next()
			a.OK = true
		}
		a.Type = p.typ()
		x = a
	}
	return x
}

func (p *parser) unary() ast.Expr {
	if p.is("-") || p.is("+") || p.is("^") || p.is("ref") || p.is("deref") || p.is("<-") {
		t := p.next()
		return &ast.UnaryExpr{Pos: pos(t), Op: t.Text, X: p.unary()}
	}
	return p.primary()
}

func (p *parser) primary() ast.Expr {
	x := p.operand()
	for {
		switch {
		case p.is("."):
			t := p.next()
			x = &ast.SelectorExpr{Pos: pos(t), X: x, Sel: p.ident()}
		case p.is("["):
			x = p.index(x)
		case p.is("("):
			x = p.call(x)
		case p.is("?"):
			return p.try(x)
		default:
			return x
		}
	}
}

func (p *parser) operand() ast.Expr {
	t := p.tok()
	switch {
	case t.Kind == lexer.Ident:
		return p.ident()
	case t.Kind == lexer.Int || t.Kind == lexer.Float || t.Kind == lexer.String || t.Kind == lexer.Char:
		p.next()
		return &ast.BasicLit{Pos: pos(t), Kind: t.Kind, Value: t.Text}
	case t.Kind == lexer.FString:
		p.next()
		return p.fstring(t)
	case isOp(t, "true") || isOp(t, "false") || isOp(t, "nil"):
		p.next()
		return &ast.Ident{Pos: pos(t), Name: t.Text}
	case isOp(t, "("):
		p.next()
		var x ast.Expr
		if p.tok().Kind == lexer.Ident && isOp(p.peek(1), ":=") {
			name := p.ident()
			p.next()
			x = &ast.NamedExpr{Pos: name.Pos, Name: name, Value: p.expr()}
		} else {
			x = p.expr()
		}
		p.expect(")")
		return x
	case isOp(t, "["):
		return p.listLit()
	case isOp(t, "{"):
		return p.dictLit()
	case isOp(t, "func"):
		return p.funcLit()
	}
	p.errorf(t, "expected expression, found %s", describe(t))
	return nil
}

// index parses x[i, j], x[T1, T2] or a slice x[lo:hi, cap=c].
func (p *parser) index(x ast.Expr) ast.Expr {
	ps := p.pos()
	p.expect("[")
	var first ast.Expr
	if !p.is(":") {
		first = p.typeArg()
	}
	if p.got(":") {
		s := &ast.SliceExpr{Pos: ps, X: x, Lo: first}
		if !p.is("]") && !p.is(",") {
			s.Hi = p.expr()
		}
		if p.got(",") {
			if t := p.tok(); t.Kind != lexer.Ident || t.Text != "cap" {
				p.errorf(t, "expected cap=, found %s", describe(t))
			}
			p.next()
			p.expect("=")
			s.Cap = p.expr()
		}
		p.expect("]")
		return s
	}
	idx := []ast.Expr{first}
	for p.got(",") && !p.is("]") {
		idx = append(idx, p.typeArg())
	}
	p.expect("]")
	return &ast.IndexExpr{Pos: ps, X: x, Indices: idx}
}

func (p *parser) call(fun ast.Expr) ast.Expr {
	c := &ast.CallExpr{Pos: p.pos(), Fun: fun}
	p.expect("(")
	for !p.is(")") {
		c.Args = append(c.Args, p.arg())
		if !p.got(",") {
			break
		}
	}
	p.expect(")")
	return c
}

func (p *parser) arg() ast.Expr {
	switch {
	case p.is("*"):
		t := p.next()
		return &ast.StarExpr{Pos: pos(t), X: p.expr()}
	case p.tok().Kind == lexer.Ident && isOp(p.peek(1), "="):
		name := p.ident()
		p.next()
		return &ast.KeywordArg{Pos: name.Pos, Name: name, Value: p.expr()}
	}
	return p.expr()
}

// try parses the ? after a call, and the error expression after it.
func (p *parser) try(x ast.Expr) ast.Expr {
	q, prev := p.tok(), p.toks[p.i-1]
	call, ok := x.(*ast.CallExpr)
	if !ok {
		p.errorf(q, "? comes after the ) of a call")
	}
	if q.Line != prev.Line || q.Col != prev.Col+1 {
		p.errorf(q, "put ? immediately after the ) of the call")
	}
	p.next()
	t := &ast.TryExpr{Pos: pos(q), Call: call}
	if p.startsExpr() {
		t.Err = p.expr()
	}
	return t
}

// startsExpr reports whether the current token can start an expression.
func (p *parser) startsExpr() bool {
	t := p.tok()
	switch t.Kind {
	case lexer.Ident, lexer.Int, lexer.Float, lexer.String, lexer.FString, lexer.Char:
		return true
	case lexer.Keyword, lexer.Op:
		switch t.Text {
		case "nil", "true", "false", "ref", "deref", "not", "func", "(", "[", "{", "-", "+", "^", "<-":
			return true
		}
	}
	return false
}
