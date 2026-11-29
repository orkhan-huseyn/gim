package parser

import (
	"strings"

	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/lexer"
)

// ParseFile parses a Pun source file. file is the name used in errors.
func ParseFile(file string, src []byte) (f *ast.File, err error) {
	p, err := newParser(file, src)
	if err != nil {
		return nil, err
	}
	defer catch(&err)
	f = &ast.File{}
	for p.is("import") || p.is("from") {
		f.Imports = append(f.Imports, p.importDecl()...)
	}
	for p.tok().Kind != lexer.EOF {
		f.Decls = append(f.Decls, p.topDecl())
	}
	return f, nil
}

// importDecl parses one import line. "import a, b as c" gives one Import
// per path.
func (p *parser) importDecl() []*ast.Import {
	if p.got("import") {
		var imports []*ast.Import
		for {
			im := &ast.Import{Pos: p.pos(), Path: p.importPath()}
			if p.got("as") {
				im.Alias = p.ident()
			}
			imports = append(imports, im)
			if !p.got(",") {
				break
			}
		}
		p.expectNewline()
		return imports
	}
	im := &ast.Import{Pos: p.pos()}
	p.expect("from")
	im.Path = p.importPath()
	p.expect("import")
	paren := p.got("(")
	for {
		in := &ast.ImportName{Pos: p.pos(), Name: p.ident()}
		if p.got("as") {
			in.Alias = p.ident()
		}
		im.Names = append(im.Names, in)
		if !p.got(",") || paren && p.is(")") {
			break
		}
	}
	if paren {
		p.expect(")")
	}
	p.expectNewline()
	return []*ast.Import{im}
}

// importPath parses a DottedName (net.http means "net/http") or a string.
func (p *parser) importPath() string {
	t := p.tok()
	if t.Kind == lexer.String {
		p.next()
		body := t.Text[1 : len(t.Text)-1]
		// shortcut: no escape decoding; import paths never need escapes.
		if t.Text[0] != t.Text[len(t.Text)-1] || body == "" || strings.ContainsAny(body, "\\\"'\n") {
			p.errorf(t, "invalid import path %s", t.Text)
		}
		return body
	}
	parts := []string{p.ident().Name}
	for p.got(".") {
		parts = append(parts, p.ident().Name)
	}
	return strings.Join(parts, "/")
}

func (p *parser) topDecl() ast.Decl {
	t := p.tok()
	switch {
	case isOp(t, "func"):
		p.next()
		d := &ast.FuncDecl{Pos: pos(t)}
		if p.got("(") {
			d.Recv = &ast.Param{Pos: p.pos(), Name: p.ident()}
			p.expect(":")
			d.Recv.Type = p.typ()
			p.expect(")")
		}
		d.Name = p.ident()
		d.TypeParams = p.typeParams()
		d.Sig = p.signature()
		d.Body = p.block()
		return d
	case isOp(t, "struct"):
		return p.structDecl()
	case isOp(t, "interface"):
		return p.interfaceDecl()
	case isOp(t, "enum"):
		return p.enumDecl()
	case p.atTypeDecl():
		d := p.typeDecl()
		p.expectNewline()
		return d
	case isOp(t, "var"):
		d := p.varDecl()
		p.expectNewline()
		return d
	case isOp(t, "const"):
		d := p.constDecl()
		p.expectNewline()
		return d
	case isOp(t, "import") || isOp(t, "from"):
		p.errorf(t, "imports must come before other declarations")
	}
	p.errorf(t, "expected declaration, found %s", describe(t))
	return nil
}

// atTypeDecl reports whether a type declaration starts here. type is not a
// keyword: it is one only before a name, so type(x) is still a call.
func (p *parser) atTypeDecl() bool {
	t := p.tok()
	return t.Kind == lexer.Ident && t.Text == "type" && p.peek(1).Kind == lexer.Ident
}

// typeDecl parses type Name Type or type Name = Type.
func (p *parser) typeDecl() *ast.TypeDecl {
	d := &ast.TypeDecl{Pos: pos(p.next()), Name: p.ident()}
	d.TypeParams = p.typeParams()
	d.Alias = p.got("=")
	d.Type = p.typ()
	return d
}

// typeParams parses the optional [T: Constraint, U] after a declared name.
func (p *parser) typeParams() []*ast.TypeParam {
	if !p.got("[") {
		return nil
	}
	var tps []*ast.TypeParam
	for !p.is("]") {
		tp := &ast.TypeParam{Pos: p.pos(), Name: p.ident()}
		if p.got(":") {
			tp.Constraint = p.constraint()
		}
		tps = append(tps, tp)
		if !p.got(",") {
			break
		}
	}
	p.expect("]")
	if len(tps) == 0 {
		p.errorf(p.tok(), "expected a type parameter")
	}
	return tps
}

// constraint parses a type set: Term { "|" Term }, Term = [ "~" ] Type.
func (p *parser) constraint() ast.Expr {
	term := func() ast.Expr {
		if p.is("~") {
			t := p.next()
			return &ast.UnaryExpr{Pos: pos(t), Op: "~", X: p.typ()}
		}
		return p.typ()
	}
	x := term()
	for p.is("|") {
		t := p.next()
		x = &ast.BinaryExpr{Pos: pos(t), Op: "|", X: x, Y: term()}
	}
	return x
}

// embeds parses the optional (T1, T2) of a struct or interface.
func (p *parser) embeds() []ast.Expr {
	var ts []ast.Expr
	if p.got("(") {
		for !p.is(")") {
			ts = append(ts, p.typ())
			if !p.got(",") {
				break
			}
		}
		p.expect(")")
	}
	return ts
}

func (p *parser) interfaceDecl() ast.Decl {
	d := &ast.InterfaceDecl{Pos: pos(p.expect("interface")), Name: p.ident()}
	d.TypeParams = p.typeParams()
	d.Embeds = p.embeds()
	p.openBlock()
	for !p.got(lexer.Dedent) {
		switch {
		case p.got("pass"):
		case p.is("func"):
			m := &ast.FuncDecl{Pos: pos(p.next())}
			m.Name, m.Sig = p.ident(), p.signature()
			d.Methods = append(d.Methods, m)
		default:
			d.Types = append(d.Types, p.constraint())
		}
		p.expectNewline()
	}
	return d
}

func (p *parser) enumDecl() ast.Decl {
	d := &ast.EnumDecl{Pos: pos(p.expect("enum")), Name: p.ident()}
	if p.got("(") {
		d.Base = p.typ()
		p.expect(")")
	}
	p.openBlock()
	for !p.got(lexer.Dedent) {
		m := &ast.EnumMember{Pos: p.pos(), Name: p.ident()}
		if p.got("=") {
			m.Value = p.expr()
		}
		p.expectNewline()
		d.Members = append(d.Members, m)
	}
	return d
}

func (p *parser) structDecl() ast.Decl {
	d := &ast.StructDecl{Pos: pos(p.expect("struct")), Name: p.ident()}
	d.TypeParams = p.typeParams()
	d.Embeds = p.embeds()
	p.openBlock()
	for !p.got(lexer.Dedent) {
		if p.got("pass") {
			p.expectNewline()
			continue
		}
		names := p.identList()
		p.expect(":")
		typ := p.typ()
		var tags []*ast.KeywordArg
		if p.is("@") {
			if len(names) > 1 {
				p.errorf(p.tok(), "a field with @tag cannot be in a group; give each field its own line")
			}
			tags = p.fieldTags()
		}
		p.expectNewline()
		// X, Y: float64 gives one Field per name, all with the same type.
		for _, name := range names {
			d.Fields = append(d.Fields, &ast.Field{Pos: name.Pos, Name: name, Type: typ, Tags: tags})
		}
	}
	return d
}

// fieldTags parses @tag(key="value", ...), Go's `key:"value" ...`.
func (p *parser) fieldTags() []*ast.KeywordArg {
	at := p.next()
	if name := p.ident(); name.Name != "tag" {
		p.errorf(at, "unknown field decorator @%s; only @tag is allowed", name.Name)
	}
	p.expect("(")
	var tags []*ast.KeywordArg
	for {
		if p.tok().Kind == lexer.String {
			p.errorf(p.tok(), `write tags as key="value", for example @tag(json="name")`)
		}
		tag := &ast.KeywordArg{Pos: p.pos(), Name: p.ident()}
		p.expect("=")
		t := p.tok()
		if t.Kind != lexer.String {
			p.errorf(t, "expected tag string, found %s", describe(t))
		}
		p.next()
		tag.Value = &ast.BasicLit{Pos: pos(t), Kind: t.Kind, Value: t.Text}
		tags = append(tags, tag)
		if !p.got(",") || p.is(")") {
			break
		}
	}
	p.expect(")")
	return tags
}

// identList parses identifier { "," identifier }.
func (p *parser) identList() []*ast.Ident {
	names := []*ast.Ident{p.ident()}
	for p.got(",") {
		names = append(names, p.ident())
	}
	return names
}
