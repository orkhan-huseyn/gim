package parser

import (
	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/lexer"
)

var augOps = map[string]bool{
	"+=": true, "-=": true, "*=": true, "/=": true, "%=": true,
	"&=": true, "|=": true, "^=": true, "<<=": true, ">>=": true, "&^=": true,
}

// openBlock parses ":" newline indent.
func (p *parser) openBlock() {
	p.expect(":")
	if !p.got(lexer.Newline) {
		p.errorf(p.tok(), "expected newline after ':', found %s; a block starts on a new line", describe(p.tok()))
	}
	if !p.got(lexer.Indent) {
		p.errorf(p.tok(), "expected an indented block, found %s", describe(p.tok()))
	}
}

// block parses a Block (docs/grammar.md §5).
func (p *parser) block() []ast.Stmt {
	p.openBlock()
	var body []ast.Stmt
	for !p.got(lexer.Dedent) {
		body = append(body, p.stmt())
	}
	return body
}

func (p *parser) expectNewline() {
	if !p.got(lexer.Newline) {
		p.errorf(p.tok(), "expected newline, found %s", describe(p.tok()))
	}
}

// eos ends a simple statement: a newline, or nothing after a dedent (a
// statement that ends with a function literal).
func (p *parser) eos() {
	if p.i > 0 && p.toks[p.i-1].Kind == lexer.Dedent {
		return
	}
	p.expectNewline()
}

func (p *parser) stmt() ast.Stmt {
	t := p.tok()
	switch {
	case isOp(t, "if"):
		return p.ifStmt()
	case isOp(t, "while"):
		s := &ast.WhileStmt{Pos: pos(p.next())}
		s.Cond = p.expr()
		s.Body = p.block()
		return s
	case isOp(t, "for"):
		s := &ast.ForStmt{Pos: pos(p.next())}
		s.Targets = p.forTargets()
		p.expect("in")
		s.Iter = p.expr()
		s.Body = p.block()
		return s
	case isOp(t, "go") || isOp(t, "defer"):
		p.next()
		s := &ast.CallStmt{Pos: pos(t), Tok: t.Text, Call: p.expr()}
		p.eos()
		return s
	case isOp(t, "select"):
		return p.selectStmt()
	case isOp(t, "switch"):
		return p.switchStmt()
	case t.Kind == lexer.Ident && isOp(p.peek(1), ":"):
		// A label is on the line of its statement (outer: for ...) or on
		// its own line before it (done: then a newline).
		label := p.ident()
		p.next()
		if p.got(lexer.Newline) && p.tok().Kind == lexer.Dedent {
			p.errorf(p.tok(), "label %s needs a statement after it; use pass", label.Name)
		}
		return &ast.LabeledStmt{Pos: label.Pos, Label: label, Stmt: p.stmt()}
	case p.atTypeDecl():
		s := p.typeDecl()
		p.eos()
		return s
	case t.Kind == lexer.Indent:
		p.errorf(t, "unexpected indent")
	}
	s := p.simpleStmt()
	p.eos()
	return s
}

func (p *parser) simpleStmt() ast.Stmt {
	t := p.tok()
	switch {
	case isOp(t, "pass"):
		p.next()
		return &ast.PassStmt{Pos: pos(t)}
	case isOp(t, "return"):
		p.next()
		s := &ast.ReturnStmt{Pos: pos(t)}
		if k := p.tok().Kind; k != lexer.Newline && k != lexer.Dedent && k != lexer.EOF {
			s.Results = p.exprList()
		}
		return s
	case isOp(t, "break") || isOp(t, "continue") || isOp(t, "fallthrough"):
		p.next()
		s := &ast.BranchStmt{Pos: pos(t), Tok: t.Text}
		if t.Text != "fallthrough" && p.tok().Kind == lexer.Ident {
			s.Label = p.ident()
		}
		return s
	case isOp(t, "goto"):
		p.next()
		return &ast.BranchStmt{Pos: pos(t), Tok: t.Text, Label: p.ident()}
	case isOp(t, "var"):
		return p.varDecl()
	case isOp(t, "const"):
		return p.constDecl()
	}
	lhs := p.exprList()
	op := p.tok()
	if isOp(op, "<-") && len(lhs) == 1 {
		p.next()
		return &ast.SendStmt{Pos: pos(op), Chan: lhs[0], Value: p.expr()}
	}
	if !isOp(op, ":=") && !isOp(op, "=") && !(op.Kind == lexer.Op && augOps[op.Text]) {
		if len(lhs) > 1 {
			p.errorf(op, "expected := or =, found %s", describe(op))
		}
		return &ast.ExprStmt{Pos: pos(t), X: lhs[0]}
	}
	p.next()
	rhs := p.exprList()
	switch {
	case augOps[op.Text] && (len(lhs) != 1 || len(rhs) != 1):
		p.errorf(op, "%s needs one target and one value", op.Text)
	case op.Text == ":=":
		for _, x := range lhs {
			if _, ok := x.(*ast.Ident); !ok {
				p.errorf(op, "the left side of := must be names")
			}
		}
	}
	return &ast.AssignStmt{Pos: pos(t), Lhs: lhs, Op: op.Text, Rhs: rhs}
}

func (p *parser) exprList() []ast.Expr {
	xs := []ast.Expr{p.expr()}
	for p.got(",") {
		xs = append(xs, p.expr())
	}
	return xs
}

// ifStmt parses if or elif. An elif becomes an IfStmt inside Else.
func (p *parser) ifStmt() ast.Stmt {
	s := &ast.IfStmt{Pos: pos(p.next())}
	s.Cond = p.expr()
	if t := p.tok(); t.Kind == lexer.Ident && t.Text == "fails" {
		call, ok := s.Cond.(*ast.CallExpr)
		if !ok {
			p.errorf(t, "fails comes after a call that is the whole condition, as in if f() fails:")
		}
		p.next()
		f := &ast.FailsExpr{Pos: pos(t), Call: call}
		if p.got("as") {
			f.Name = p.ident()
		}
		s.Cond = f
	}
	s.Body = p.block()
	switch {
	case p.is("elif"):
		s.Else = []ast.Stmt{p.ifStmt()}
	case p.got("else"):
		s.Else = p.block()
	}
	return s
}

func (p *parser) switchStmt() ast.Stmt {
	s := &ast.SwitchStmt{Pos: pos(p.next())}
	if !p.is(":") {
		s.Subject = p.expr()
	}
	// switch type(x) as v is parsed as the type assertion type(x) as v.
	subject := s.Subject
	if a, ok := subject.(*ast.TypeAssertExpr); ok && !a.OK {
		if bind, ok := a.Type.(*ast.Ident); ok && isTypeCall(a.X) {
			subject, s.Bind = a.X, bind
		}
	}
	if isTypeCall(subject) {
		s.TypeSwitch, s.Subject = true, subject.(*ast.CallExpr).Args[0]
	}
	p.openBlock()
	for !p.got(lexer.Dedent) {
		if p.is("default") {
			s.Cases = append(s.Cases, &ast.CaseClause{Pos: pos(p.next()), Body: p.block()})
			continue
		}
		c := &ast.CaseClause{Pos: pos(p.expect("case"))}
		switch t := p.tok(); {
		case t.Kind == lexer.Ident && t.Text == "_" && isOp(p.peek(1), ":"):
			p.errorf(t, "use default instead of case _")
		case s.TypeSwitch:
			c.Values = []ast.Expr{p.caseType()}
			for p.got("|") {
				c.Values = append(c.Values, p.caseType())
			}
		case s.Subject == nil:
			c.Values = []ast.Expr{p.expr()}
		default:
			// "|" separates values, so values are parsed above the "|" level.
			c.Values = []ast.Expr{p.binary(bitXorLevel)}
			for p.got("|") {
				c.Values = append(c.Values, p.binary(bitXorLevel))
			}
		}
		c.Body = p.block()
		s.Cases = append(s.Cases, c)
	}
	return s
}

func (p *parser) selectStmt() ast.Stmt {
	s := &ast.SelectStmt{Pos: pos(p.expect("select"))}
	p.openBlock()
	for !p.got(lexer.Dedent) {
		c := &ast.CommClause{Pos: p.pos()}
		if !p.got("default") {
			p.expect("case")
			c.Comm = p.simpleStmt()
		}
		c.Body = p.block()
		s.Cases = append(s.Cases, c)
	}
	return s
}

// isTypeCall reports whether x is type(e) with one argument.
func isTypeCall(x ast.Expr) bool {
	c, ok := x.(*ast.CallExpr)
	if !ok || len(c.Args) != 1 {
		return false
	}
	fn, ok := c.Fun.(*ast.Ident)
	_, kw := c.Args[0].(*ast.KeywordArg)
	return ok && fn.Name == "type" && !kw
}

// caseType parses a type or nil in a type switch case.
func (p *parser) caseType() ast.Expr {
	if p.is("nil") {
		t := p.next()
		return &ast.Ident{Pos: pos(t), Name: "nil"}
	}
	return p.typ()
}

// signature parses Parameters [ "->" Result ].
func (p *parser) signature() *ast.Signature {
	sig := &ast.Signature{}
	p.expect("(")
	// Names without a type, as a and b in (a, b: int), wait for the next type.
	var untyped []*ast.Param
	for !p.is(")") {
		prm := &ast.Param{Pos: p.pos()}
		prm.Variadic = p.got("*")
		prm.Name = p.ident()
		if prm.Variadic || !p.is(",") {
			if prm.Variadic && len(untyped) > 0 {
				p.errorf(p.tok(), "a variadic parameter cannot share a type")
			}
			p.expect(":")
			prm.Type = p.typ()
			for _, u := range untyped {
				u.Type = prm.Type
			}
			untyped = nil
		} else {
			untyped = append(untyped, prm)
		}
		sig.Params = append(sig.Params, prm)
		if !p.got(",") {
			break
		}
	}
	if len(untyped) > 0 {
		p.errorf(p.tok(), "expected :, found %s", describe(p.tok()))
	}
	p.expect(")")
	if p.got("->") {
		sig.Results = p.result()
	}
	return sig
}

func (p *parser) funcLit() ast.Expr {
	t := p.expect("func")
	sig := p.signature()
	return &ast.FuncLit{Pos: pos(t), Sig: sig, Body: p.block()}
}

// varDecl parses var Names: Type [= Value] or var Name = Value.
func (p *parser) varDecl() *ast.VarDecl {
	d := &ast.VarDecl{Pos: pos(p.expect("var")), Names: p.identList()}
	if p.got(":") {
		d.Type = p.typ()
	}
	if len(d.Names) > 1 && (d.Type == nil || p.is("=")) {
		p.errorf(p.tok(), "a var with several names takes a type and no value; use := for values")
	}
	if d.Type == nil || p.is("=") {
		p.expect("=")
		d.Value = p.expr()
	}
	return d
}

// constDecl parses const Name[: Type] = Value.
func (p *parser) constDecl() *ast.ConstDecl {
	d := &ast.ConstDecl{Pos: pos(p.expect("const")), Name: p.ident()}
	if p.got(":") {
		d.Type = p.typ()
	}
	p.expect("=")
	d.Value = p.expr()
	return d
}
