package lower

import (
	goast "go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"sort"
	"strconv"

	"github.com/orkhan-huseyn/pun/internal/ast"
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
	sprintf := &goast.CallExpr{Fun: &goast.SelectorExpr{X: id(l.pkg("fmt")), Sel: id("Sprintf")}, Args: []goast.Expr{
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
// for an enum of the package, and pkg.T.M for a Go type T (see goEnumMember).
// It returns nil if x is not an enum member.
// shortcut: a local variable named like an enum is not seen; add scopes when
// the resolver exists.
func (l *lowerer) enumMember(x *ast.SelectorExpr) goast.Expr {
	if sel, ok := x.X.(*ast.SelectorExpr); ok {
		return l.goEnumMember(sel, x.Sel)
	}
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

// goStruct reports whether x is pkg.T for a struct type T of an imported
// package, so that pkg.T() is the zero value pkg.T{}.
func (l *lowerer) goStruct(x ast.Expr) bool {
	sel, ok := x.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	p, ok := sel.X.(*ast.Ident)
	if !ok || l.pkgs[p.Name] == "" {
		return false
	}
	pkg, err := l.importer.Import(l.pkgs[p.Name])
	if err != nil {
		return false // go build reports the missing package
	}
	tn, ok := pkg.Scope().Lookup(sel.Sel.Name).(*types.TypeName)
	if !ok {
		return false
	}
	_, isStruct := tn.Type().Underlying().(*types.Struct)
	return isStruct
}

// goEnumMember lowers pkg.T.M, where T is a type of the imported package pkg.
// The members of T are its exported constants of type T in pkg; a constant
// named T_M, as Pun makes them, is the member M. pkg.T.values is a slice of the
// members sorted by value, because export data has no declaration order. It
// returns nil if typ is not pkg.T, for example http.DefaultClient.Get.
func (l *lowerer) goEnumMember(typ *ast.SelectorExpr, sel *ast.Ident) goast.Expr {
	p, ok := typ.X.(*ast.Ident)
	if !ok || l.pkgs[p.Name] == "" {
		return nil
	}
	pkg, err := l.importer.Import(l.pkgs[p.Name])
	if err != nil {
		return nil // go build reports the missing package
	}
	tn, ok := pkg.Scope().Lookup(typ.Sel.Name).(*types.TypeName)
	if !ok {
		return nil
	}
	var members []*types.Const
	for _, n := range pkg.Scope().Names() {
		if c, ok := pkg.Scope().Lookup(n).(*types.Const); ok && c.Exported() && types.Identical(c.Type(), tn.Type()) {
			members = append(members, c)
		}
	}
	qual := func(name string) goast.Expr { return &goast.SelectorExpr{X: id(p.Name), Sel: id(name)} }
	if sel.Name == "values" {
		sort.SliceStable(members, func(i, j int) bool {
			return constant.Compare(members[i].Val(), token.LSS, members[j].Val())
		})
		lit := &goast.CompositeLit{Type: &goast.ArrayType{Elt: qual(tn.Name())}}
		for _, c := range members {
			lit.Elts = append(lit.Elts, qual(c.Name()))
		}
		return lit
	}
	for _, c := range members {
		if c.Name() == sel.Name || c.Name() == tn.Name()+"_"+sel.Name {
			return qual(c.Name())
		}
	}
	l.errorf(sel, "%s.%s has no member %s", p.Name, tn.Name(), sel.Name)
	return nil
}
