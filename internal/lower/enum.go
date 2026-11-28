package lower

import (
	goast "go/ast"
	"go/token"
	"strconv"

	"github.com/orkhan-huseyn/gim/internal/ast"
)

// integerTypes are the base types that let enum members count up.
var integerTypes = map[string]bool{
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true,
	"uintptr": true, "byte": true, "rune": true,
}

// enumDecls lowers enum Color: to a type, one Go constant Color_M per member
// in iota blocks, a String method and Color_values (docs/grammar.md §3).
func (l *lowerer) enumDecls(d *ast.EnumDecl) []goast.Decl {
	name := d.Name.Name
	var base goast.Expr = id("int")
	integer := true
	if d.Base != nil {
		base = l.typ(d.Base)
		b, ok := d.Base.(*ast.Ident)
		integer = ok && integerTypes[b.Name]
	}
	decls := []goast.Decl{&goast.GenDecl{Doc: l.line(d.Pos), Tok: token.TYPE, Specs: []goast.Spec{
		&goast.TypeSpec{Name: id(name), Type: base}}}}

	seen := map[string]bool{}
	var block *goast.GenDecl
	var consts []goast.Expr
	for i, m := range d.Members {
		switch {
		case m.Name.Name == "values":
			l.errorf(m, "an enum member cannot be named values")
		case seen[m.Name.Name]:
			l.errorf(m, "%s is declared twice in enum %s", m.Name.Name, name)
		case !integer && m.Value == nil:
			l.errorf(m, "%s needs a value: only integer enums count up", m.Name.Name)
		}
		seen[m.Name.Name] = true
		c := id(name + "_" + m.Name.Name)
		consts = append(consts, c)
		spec := &goast.ValueSpec{Names: []*goast.Ident{c}}
		switch {
		case !integer:
			spec.Type, spec.Values = id(name), []goast.Expr{l.expr(m.Value)}
		case m.Value != nil:
			// A member with a value starts a block that counts up from it.
			block = nil
			spec.Type = id(name)
			spec.Values = []goast.Expr{&goast.BinaryExpr{X: paren(l.expr(m.Value)), Op: token.ADD, Y: id("iota")}}
		case i == 0:
			spec.Type, spec.Values = id(name), []goast.Expr{id("iota")}
		}
		if block == nil {
			block = &goast.GenDecl{Tok: token.CONST, Lparen: 1}
			decls = append(decls, block)
		}
		block.Specs = append(block.Specs, spec)
	}

	// String returns the member name, or Color(7) for other values. An if
	// chain, not a switch, so that members with the same value compile.
	recv := id("e")
	body := &goast.BlockStmt{}
	for i, m := range d.Members {
		body.List = append(body.List, &goast.IfStmt{
			Cond: &goast.BinaryExpr{X: recv, Op: token.EQL, Y: consts[i]},
			Body: &goast.BlockStmt{List: []goast.Stmt{&goast.ReturnStmt{Results: []goast.Expr{
				&goast.BasicLit{Kind: token.STRING, Value: strconv.Quote(m.Name.Name)}}}}},
		})
	}
	// Converting to the base type drops String, so %v does not recurse.
	sprintf := &goast.CallExpr{Fun: &goast.SelectorExpr{X: id(l.fmtPkg()), Sel: id("Sprintf")}, Args: []goast.Expr{
		&goast.BasicLit{Kind: token.STRING, Value: strconv.Quote(name + "(%v)")},
		&goast.CallExpr{Fun: base, Args: []goast.Expr{recv}},
	}}
	body.List = append(body.List, &goast.ReturnStmt{Results: []goast.Expr{sprintf}})
	decls = append(decls, &goast.FuncDecl{
		Recv: &goast.FieldList{List: []*goast.Field{{Names: []*goast.Ident{recv}, Type: id(name)}}},
		Name: id("String"),
		Type: &goast.FuncType{Params: &goast.FieldList{}, Results: &goast.FieldList{List: []*goast.Field{{Type: id("string")}}}},
		Body: body,
	})

	values := &goast.CompositeLit{Type: &goast.ArrayType{Elt: id(name)}, Elts: consts}
	decls = append(decls, &goast.FuncDecl{
		Name: id(name + "_values"),
		Type: &goast.FuncType{Params: &goast.FieldList{}, Results: &goast.FieldList{List: []*goast.Field{{Type: &goast.ArrayType{Elt: id(name)}}}}},
		Body: &goast.BlockStmt{List: []goast.Stmt{&goast.ReturnStmt{Results: []goast.Expr{values}}}},
	})
	return decls
}

// enumMember lowers Color.Red to Color_Red and Color.values to Color_values
// for an enum of the package. It returns nil if x is not one.
// shortcut: a local variable named like an enum is not seen; add scopes when
// the resolver exists.
func (l *lowerer) enumMember(x *ast.SelectorExpr) goast.Expr {
	e, ok := x.X.(*ast.Ident)
	if !ok || l.enums[e.Name] == nil {
		return nil
	}
	if x.Sel.Name == "values" {
		return id(e.Name + "_values")
	}
	for _, m := range l.enums[e.Name].Members {
		if m.Name.Name == x.Sel.Name {
			return id(e.Name + "_" + m.Name.Name)
		}
	}
	l.errorf(x.Sel, "enum %s has no member %s", e.Name, x.Sel.Name)
	return nil
}
