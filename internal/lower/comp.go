package lower

import (
	goast "go/ast"
	"go/token"
	"go/types"
	"strconv"

	"github.com/orkhan-huseyn/pun/internal/ast"
)

// Pass 1 writes [Elt for x in xs if c] as
//
//	__pun_slicecomp(func() { for _, x := range xs { if c { __pun_yield(Elt) } } })
//
// and a dict comprehension with __pun_dictcomp and __pun_yield2(Key, Value).
// The loops are ordinary for and if statements. Once the type check knows
// the type of Elt, comps writes a function that builds and returns the
// slice or dict.
const (
	listCompMark = "__pun_slicecomp"
	dictCompMark = "__pun_dictcomp"
	yieldMark    = "__pun_yield"
	yield2Mark   = "__pun_yield2"
	compResult   = "__result"
)

func (l *lowerer) comp(mark string, clauses []*ast.Comp, yield *ast.CallExpr) goast.Expr {
	body := []ast.Stmt{&ast.ExprStmt{Pos: yield.Pos, X: yield}}
	for i := len(clauses) - 1; i >= 0; i-- {
		c := clauses[i]
		if c.Targets == nil {
			body = []ast.Stmt{&ast.IfStmt{Pos: c.Pos, Cond: c.X, Body: body}}
		} else {
			body = []ast.Stmt{&ast.ForStmt{Pos: c.Pos, Targets: c.Targets, Iter: c.X, Body: body}}
		}
	}
	return placeholder(mark, &goast.FuncLit{Type: &goast.FuncType{Params: &goast.FieldList{}}, Body: l.block(body)})
}

func (l *lowerer) listComp(x *ast.ListComp) goast.Expr {
	yield := &ast.CallExpr{Pos: x.Pos, Fun: &ast.Ident{Pos: x.Pos, Name: yieldMark}, Args: []ast.Expr{x.Elt}}
	return l.comp(listCompMark, x.Clauses, yield)
}

func (l *lowerer) dictComp(x *ast.DictComp) goast.Expr {
	yield := &ast.CallExpr{Pos: x.Pos, Fun: &ast.Ident{Pos: x.Pos, Name: yield2Mark}, Args: []ast.Expr{x.Key, x.Value}}
	return l.comp(dictCompMark, x.Clauses, yield)
}

// comps finishes the comprehensions whose element types are known, and
// reports whether it changed a file. A comprehension inside another one is
// finished first; the outer one waits for the next round.
func comps(files []*goast.File, info *types.Info, pkg *types.Package) bool {
	changed := false
	for _, f := range files {
		q := fileQualifier(f, pkg)
		replaceAll(f, func(x goast.Expr) goast.Expr {
			lit, dict, ok := compLit(x)
			if !ok {
				return x
			}
			yield := findYield(lit.Body)
			// typ makes a new node at each use: a node is printed in one place.
			var typ func(p token.Pos) goast.Expr
			if c := x.(*goast.CallExpr); len(c.Args) == 2 {
				// The type of the target, from markComp.
				target, _ := strconv.Unquote(c.Args[1].(*goast.BasicLit).Value)
				typ = func(p token.Pos) goast.Expr { return parseTypeAt(target, p) }
			} else {
				var t []types.Type
				for _, a := range yield.Args {
					at := info.TypeOf(a)
					if at == nil || at == types.Typ[types.Invalid] {
						return x
					}
					t = append(t, types.Default(at))
				}
				typ = func(p token.Pos) goast.Expr { return &goast.ArrayType{Lbrack: p, Elt: typeExpr(t[0], q, p)} }
				if dict {
					typ = func(p token.Pos) goast.Expr {
						return &goast.MapType{Map: p, Key: typeExpr(t[0], q, p), Value: typeExpr(t[1], q, p)}
					}
				}
			}
			// New nodes get the positions of the code they replace, so the
			// printer keeps them on one line.
			// They stay before the //line comments of the body.
			start, at := lit.Type.Func, yield.Lparen
			name := func(p token.Pos) *goast.Ident { return &goast.Ident{NamePos: p, Name: compResult} }
			var add goast.Stmt = &goast.AssignStmt{Lhs: []goast.Expr{name(at)}, TokPos: at, Tok: token.ASSIGN,
				Rhs: []goast.Expr{&goast.CallExpr{Fun: &goast.Ident{NamePos: at, Name: "append"}, Lparen: at, Args: []goast.Expr{name(at), yield.Args[0]}, Rparen: yield.Rparen}}}
			var init goast.Stmt = &goast.DeclStmt{Decl: &goast.GenDecl{TokPos: start, Tok: token.VAR,
				Specs: []goast.Spec{&goast.ValueSpec{Names: []*goast.Ident{name(start)}, Type: typ(start)}}}}
			if dict {
				add = &goast.AssignStmt{Lhs: []goast.Expr{&goast.IndexExpr{X: name(at), Lbrack: at, Index: yield.Args[0], Rbrack: at}},
					TokPos: at, Tok: token.ASSIGN, Rhs: []goast.Expr{yield.Args[1]}}
				init = &goast.AssignStmt{Lhs: []goast.Expr{name(start)}, TokPos: start, Tok: token.DEFINE,
					Rhs: []goast.Expr{&goast.CompositeLit{Type: typ(start), Lbrace: start, Rbrace: start}}}
			}
			replaceYield(lit.Body, add)
			lit.Type.Results = &goast.FieldList{List: []*goast.Field{{Type: typ(start)}}}
			ret := &goast.ReturnStmt{Return: lit.Body.Rbrace, Results: []goast.Expr{name(lit.Body.Rbrace)}}
			lit.Body.List = append(append([]goast.Stmt{init}, lit.Body.List...), ret)
			changed = true
			return &goast.CallExpr{Fun: lit}
		})
	}
	return changed
}

// untypedComp reports the first comprehension that is still not finished.
func untypedComp(f *goast.File, fset *token.FileSet) error {
	var err error
	goast.Inspect(f, func(n goast.Node) bool {
		if x, ok := n.(goast.Expr); ok && err == nil {
			if _, _, ok := compLit(x); ok {
				err = errorAt(fset, x, "cannot find the element type of this comprehension")
			}
		}
		return err == nil
	})
	return err
}

func compLit(x goast.Expr) (lit *goast.FuncLit, dict, ok bool) {
	if arg, ok := placeholderArg(x, listCompMark); ok {
		return arg.(*goast.FuncLit), false, true
	}
	if arg, ok := placeholderArg(x, dictCompMark); ok {
		return arg.(*goast.FuncLit), true, true
	}
	return nil, false, false
}

// findYield returns the yield call of a comprehension body. It does not look
// inside nested comprehensions, which have their own.
func findYield(body *goast.BlockStmt) *goast.CallExpr {
	var yield *goast.CallExpr
	goast.Inspect(body, func(n goast.Node) bool {
		if x, ok := n.(goast.Expr); ok {
			if _, _, nested := compLit(x); nested {
				return false
			}
		}
		if c, ok := n.(*goast.CallExpr); ok && yield == nil {
			if name, ok := c.Fun.(*goast.Ident); ok && (name.Name == yieldMark || name.Name == yield2Mark) {
				yield = c
			}
		}
		return yield == nil
	})
	return yield
}

// replaceYield puts add in place of the statement that holds the yield call.
func replaceYield(body *goast.BlockStmt, add goast.Stmt) {
	goast.Inspect(body, func(n goast.Node) bool {
		if x, ok := n.(goast.Expr); ok {
			if _, _, nested := compLit(x); nested {
				return false
			}
		}
		b, ok := n.(*goast.BlockStmt)
		if !ok {
			return true
		}
		for i, s := range b.List {
			if e, ok := s.(*goast.ExprStmt); ok {
				if c, ok := e.X.(*goast.CallExpr); ok {
					if name, ok := c.Fun.(*goast.Ident); ok && (name.Name == yieldMark || name.Name == yield2Mark) {
						b.List[i] = add
						return false
					}
				}
			}
		}
		return true
	})
}
