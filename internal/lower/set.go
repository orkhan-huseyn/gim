package lower

import (
	goast "go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/orkhan-huseyn/pun/internal/ast"
)

// A set[T] is a Go map[T]struct{}. Literals and comprehensions are dict
// literals and dict comprehensions with struct{}{} values. set(xs), x in s
// and the set methods need the types of their operands, so sets rewrites
// them between type checks, and pass 2 finishes x in s (setIn).
const (
	toSetMark = "__pun_toset"
	inMark    = "__pun_in"
)

// emptyValue is struct{}{}, the value of each set element.
func emptyValue() goast.Expr { return &goast.CompositeLit{Type: emptyStruct()} }

func isSetType(fun ast.Expr) bool {
	ix, ok := fun.(*ast.IndexExpr)
	if !ok {
		return false
	}
	base, ok := ix.X.(*ast.Ident)
	return ok && base.Name == "set"
}

func (l *lowerer) setLit(x *ast.SetLit) goast.Expr {
	empties := make([]goast.Expr, len(x.Elts))
	for i := range empties {
		empties[i] = emptyValue()
	}
	return placeholder("__pun_dict", placeholder("__pun_slice", l.exprs(x.Elts)...), placeholder("__pun_slice", empties...))
}

func (l *lowerer) setComp(x *ast.SetComp) goast.Expr {
	yield := &ast.CallExpr{Pos: x.Pos, Fun: &ast.Ident{Pos: x.Pos, Name: yield2Mark}, Args: []ast.Expr{x.Elt}}
	c := l.comp(dictCompMark, x.Clauses, yield)
	y := findYield(c.(*goast.CallExpr).Args[0].(*goast.FuncLit).Body)
	y.Args = append(y.Args, emptyValue())
	return c
}

// toSet lowers set(xs). sets writes the loop once the type of xs is known.
func (l *lowerer) toSet(c *ast.CallExpr) goast.Expr {
	if len(c.Args) != 1 {
		l.errorf(c, "set takes one slice, array or iterator; an empty set needs a type, for example set[int]()")
	}
	return placeholder(toSetMark, l.expr(c.Args[0]))
}

// isSet reports whether t is a set: a map with struct{} values.
func isSet(t types.Type) bool {
	if t == nil {
		return false
	}
	m, ok := t.Underlying().(*types.Map)
	return ok && types.Identical(m.Elem(), types.NewStruct(nil, nil))
}

// setMethods are the Go templates of the set methods. __A is the set, __B
// the argument and S the set type. maps marks the ones that need package maps.
var setMethods = map[string]struct {
	args int
	src  string
	maps bool
}{
	"remove":       {1, `delete(__A, __B)`, false},
	"clear":        {0, `clear(__A)`, false},
	"update":       {1, `maps.Copy(__A, __B)`, true},
	"copy":         {0, `maps.Clone(__A)`, true},
	"equal":        {1, `maps.Equal(__A, __B)`, true},
	"union":        {1, `func() S { __result := S{}; maps.Copy(__result, __A); maps.Copy(__result, __B); return __result }()`, true},
	"intersection": {1, `func() S { __result, __other := S{}, __B; for __x := range __A { if _, ok := __other[__x]; ok { __result[__x] = struct{}{} } }; return __result }()`, false},
	"difference":   {1, `func() S { __result, __other := S{}, __B; for __x := range __A { if _, ok := __other[__x]; !ok { __result[__x] = struct{}{} } }; return __result }()`, false},
	"issubset":     {1, `func() bool { __other := __B; for __x := range __A { if _, ok := __other[__x]; !ok { return false } }; return true }()`, false},
	"issuperset":   {1, `func() bool { __other := __A; for __x := range __B { if _, ok := __other[__x]; !ok { return false } }; return true }()`, false},
}

// expand parses the Go template src at pos and puts a and b in place of __A
// and __B.
func expand(src string, pos token.Pos, a, b goast.Expr) goast.Expr {
	x := parseTypeAt(src, pos)
	replaceAll(x, func(e goast.Expr) goast.Expr {
		if i, ok := e.(*goast.Ident); ok && i.Name == "__A" {
			return a
		} else if ok && i.Name == "__B" {
			return b
		}
		return e
	})
	return x
}

// sets rewrites set(xs), s.add(x) and the other set methods once the types
// of their operands are known. It reports whether it changed a file.
func sets(files []*goast.File, info *types.Info, pkg *types.Package) bool {
	changed := false
	for _, f := range files {
		q := fileQualifier(f, pkg)
		// s.add(x) is a statement: s[x] = struct{}{}.
		goast.Inspect(f, func(n goast.Node) bool {
			var list []goast.Stmt
			switch n := n.(type) {
			case *goast.BlockStmt:
				list = n.List
			case *goast.CaseClause:
				list = n.Body
			case *goast.CommClause:
				list = n.Body
			}
			for i, s := range list {
				e, ok := s.(*goast.ExprStmt)
				if !ok {
					continue
				}
				c, sel, ok := setCall(e.X, info)
				if ok && sel.Sel.Name == "add" && len(c.Args) == 1 {
					list[i] = &goast.AssignStmt{Lhs: []goast.Expr{&goast.IndexExpr{X: sel.X, Lbrack: c.Lparen, Index: c.Args[0], Rbrack: c.Rparen}},
						TokPos: c.Rparen, Tok: token.ASSIGN, Rhs: []goast.Expr{&goast.CompositeLit{Type: emptyStruct(), Lbrace: c.Rparen, Rbrace: c.Rparen}}}
					changed = true
				}
			}
			return true
		})
		replaceAll(f, func(x goast.Expr) goast.Expr {
			if arg, ok := placeholderArg(x, toSetMark); ok {
				if s := toSetLoop(arg, info, q, x.Pos()); s != nil {
					changed = true
					return s
				}
				return x
			}
			c, sel, ok := setCall(x, info)
			if !ok {
				return x
			}
			m, ok := setMethods[sel.Sel.Name]
			if !ok || len(c.Args) != m.args {
				return x
			}
			src := m.src
			if m.maps {
				src = strings.ReplaceAll(src, "maps.", addImport(f, "maps")+".")
			}
			src = strings.ReplaceAll(src, "S", types.TypeString(info.TypeOf(sel.X), q))
			var b goast.Expr
			if m.args == 1 {
				b = c.Args[0]
			}
			changed = true
			return expand(src, c.Pos(), sel.X, b)
		})
	}
	return changed
}

// setCall matches a call of a method that the set type of the receiver does
// not have, such as s.add(x). A named set type can declare its own add.
func setCall(x goast.Expr, info *types.Info) (*goast.CallExpr, *goast.SelectorExpr, bool) {
	c, ok := x.(*goast.CallExpr)
	if !ok {
		return nil, nil, false
	}
	sel, ok := c.Fun.(*goast.SelectorExpr)
	if !ok || info.Uses[sel.Sel] != nil || !isSet(info.TypeOf(sel.X)) {
		return nil, nil, false
	}
	return c, sel, true
}

// toSetLoop writes set(xs) as a function that adds each element of xs to a
// new set. It returns nil while the type of xs is unknown.
func toSetLoop(xs goast.Expr, info *types.Info, q types.Qualifier, pos token.Pos) goast.Expr {
	t := info.TypeOf(xs)
	if t == nil {
		return nil
	}
	var elem types.Type
	loop := "for __x := range __A"
	switch u := t.Underlying().(type) {
	case *types.Slice:
		elem, loop = u.Elem(), "for _, __x := range __A"
	case *types.Array:
		elem, loop = u.Elem(), "for _, __x := range __A"
	case *types.Map:
		elem = u.Key()
	case *types.Chan:
		elem = u.Elem()
	case *types.Signature: // iter.Seq[T]
		if u.Params().Len() == 1 {
			if yield, ok := u.Params().At(0).Type().Underlying().(*types.Signature); ok && yield.Params().Len() == 1 {
				elem = yield.Params().At(0).Type()
			}
		}
	}
	if elem == nil {
		return nil
	}
	s := "map[" + types.TypeString(elem, q) + "]struct{}"
	return expand("func() "+s+" { __result := "+s+"{}; "+loop+" { __result[__x] = struct{}{} }; return __result }()", pos, xs, nil)
}

// addImport imports path in f if f does not, and returns its local name.
// shortcut: a local variable with the package's name hides it; pick a free alias if that happens.
func addImport(f *goast.File, path string) string {
	quoted := `"` + path + `"`
	for _, im := range f.Imports {
		if im.Path.Value == quoted {
			if im.Name != nil {
				return im.Name.Name
			}
			return path
		}
	}
	spec := &goast.ImportSpec{Path: &goast.BasicLit{Kind: token.STRING, Value: quoted}}
	f.Imports = append(f.Imports, spec)
	if d, ok := f.Decls[0].(*goast.GenDecl); ok && d.Tok == token.IMPORT {
		if !d.Lparen.IsValid() {
			d.Lparen, d.Rparen = d.TokPos, d.End()
		}
		d.Specs = append(d.Specs, spec)
		return path
	}
	f.Decls = append([]goast.Decl{&goast.GenDecl{Tok: token.IMPORT, Specs: []goast.Spec{spec}}}, f.Decls...)
	return path
}

// setIn finishes x in s outside the condition of an if (see ifIn). On a set
// or dict it is a function call that looks up x; on a str it calls
// strings.Contains or strings.ContainsRune; on a slice slices.Contains; on an
// array a loop.
func setIn(x goast.Expr, f *goast.File, info *types.Info, fset *token.FileSet) (goast.Expr, error) {
	c, _ := inCond(x)
	if c == nil || c != x {
		return x, nil
	}
	elem, s := c.Args[0], c.Args[1]
	t := info.TypeOf(s)
	if t == nil {
		return x, errorAt(fset, s, "cannot find the type of the right side of in")
	}
	switch u := t.Underlying().(type) {
	case *types.Map:
		return expand(`func() bool { _, ok := __A[__B]; return ok }()`, c.Pos(), s, elem), nil
	case *types.Slice:
		return expand(addImport(f, "slices")+`.Contains(__A, __B)`, c.Pos(), s, elem), nil
	case *types.Array:
		return expand(`func() bool { for _, __x := range __A { if __x == __B { return true } }; return false }()`, c.Pos(), s, elem), nil
	case *types.Basic:
		if u.Info()&types.IsString == 0 {
			break
		}
		if b, ok := info.TypeOf(elem).Underlying().(*types.Basic); ok {
			switch {
			case b.Info()&types.IsString != 0:
				return expand(addImport(f, "strings")+`.Contains(__A, __B)`, c.Pos(), s, elem), nil
			case b.Kind() == types.Int32 || b.Kind() == types.UntypedRune:
				return expand(addImport(f, "strings")+`.ContainsRune(__A, __B)`, c.Pos(), s, elem), nil
			}
		}
		return x, errorAt(fset, elem, "in on a str needs a str or char on the left")
	}
	return x, errorAt(fset, s, "in works on a set, dict, slice, array or str")
}

// inCond matches the condition x in s or x not in s on a set or dict.
func inCond(cond goast.Expr) (call *goast.CallExpr, not bool) {
	if u, ok := cond.(*goast.UnaryExpr); ok && u.Op == token.NOT {
		cond, not = u.X, true
	}
	if p, ok := cond.(*goast.ParenExpr); ok {
		cond = p.X
	}
	c, ok := cond.(*goast.CallExpr)
	if !ok {
		return nil, false
	}
	if fn, ok := c.Fun.(*goast.Ident); !ok || fn.Name != inMark {
		return nil, false
	}
	return c, not
}

// ifIn writes if x in s as if _, ok := s[x]; ok. It leaves an if whose
// branches use a variable named ok, which the new ok would hide.
func ifIn(s *goast.IfStmt, info *types.Info) {
	c, not := inCond(s.Cond)
	if c == nil || s.Init != nil || !isMap(info.TypeOf(c.Args[1])) || usesName(s, "ok") {
		return
	}
	ok := &goast.Ident{NamePos: c.Pos(), Name: "ok"}
	s.Init = &goast.AssignStmt{Lhs: []goast.Expr{&goast.Ident{NamePos: c.Pos(), Name: "_"}, ok}, TokPos: c.Pos(), Tok: token.DEFINE,
		Rhs: []goast.Expr{&goast.IndexExpr{X: c.Args[1], Lbrack: c.Pos(), Index: c.Args[0], Rbrack: c.Rparen}}}
	s.Cond = &goast.Ident{NamePos: c.Rparen, Name: "ok"}
	if not {
		s.Cond = &goast.UnaryExpr{OpPos: c.Rparen, Op: token.NOT, X: s.Cond}
	}
}

func isMap(t types.Type) bool {
	if t == nil {
		return false
	}
	_, ok := t.Underlying().(*types.Map)
	return ok
}

func usesName(n goast.Node, name string) bool {
	found := false
	goast.Inspect(n, func(n goast.Node) bool {
		if i, ok := n.(*goast.Ident); ok && i.Name == name {
			found = true
		}
		return !found
	})
	return found
}
