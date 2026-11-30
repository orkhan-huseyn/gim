package lower

import (
	"fmt"
	goast "go/ast"
	"go/token"
	"go/types"

	"github.com/orkhan-huseyn/pun/internal/ast"
)

// errVar is the error variable of ? and fails until nameErr names it.
const errVar = "__pun_err"

// funcBody lowers the body of a function with signature sig. sig is nil for
// a lambda, whose results are not known in pass 1.
func (l *lowerer) funcBody(sig *ast.Signature, body []ast.Stmt) *goast.BlockStmt {
	outer := l.sig
	l.sig = sig
	defer func() { l.sig = outer }()
	return l.block(body)
}

// try lowers f()? as a statement (lhs is nil) or as the right side of :=
// or = with targets lhs.
func (l *lowerer) try(t *ast.TryExpr, lhs []ast.Expr, op string) []goast.Stmt {
	if l.sig == nil {
		l.errorf(t, "? in a lambda is not supported yet; use a func literal with its result types")
	}
	res := l.sig.Results
	if n := len(res); n == 0 || !isIdent(res[n-1], "error") {
		l.errorf(t, "? needs a function whose last result is error; add error to the results, or use if f() fails:")
	}
	ret := &goast.ReturnStmt{}
	for _, r := range res[:len(res)-1] {
		// Pass 2 writes the zero value of each other result.
		ret.Results = append(ret.Results, &goast.CallExpr{Fun: &goast.IndexExpr{X: id("__pun_zero"), Index: l.typ(r)}})
	}
	var e goast.Expr = id(errVar)
	if t.Err != nil {
		e = l.handler(t.Err)
	}
	ret.Results = append(ret.Results, e)
	check := &goast.IfStmt{
		Cond: &goast.BinaryExpr{X: id(errVar), Op: token.NEQ, Y: id("nil")},
		Body: &goast.BlockStmt{List: []goast.Stmt{ret}},
	}
	call := l.expr(t.Call)
	if lhs == nil {
		// Pass 2 adds a _ for each result before the error.
		check.Init = &goast.AssignStmt{Lhs: []goast.Expr{id(errVar)}, Tok: token.DEFINE, Rhs: []goast.Expr{placeholder("__pun_try", call)}}
		return []goast.Stmt{check}
	}
	var out []goast.Stmt
	tok := token.DEFINE
	if op == "=" {
		tok = token.ASSIGN
		if !l.errDeclared {
			spec := &goast.ValueSpec{Names: []*goast.Ident{id(errVar)}, Type: id("error")}
			out = append(out, &goast.DeclStmt{Decl: &goast.GenDecl{Tok: token.VAR, Specs: []goast.Spec{spec}}})
		}
	}
	l.errDeclared = true
	assign := &goast.AssignStmt{Lhs: append(l.exprs(lhs), id(errVar)), Tok: tok, Rhs: []goast.Expr{call}}
	return append(out, assign, check)
}

// handler lowers the error expression after ?, in which err is the error of
// the call.
func (l *lowerer) handler(x ast.Expr) goast.Expr {
	g := l.expr(x)
	var rename func(goast.Node) bool
	rename = func(n goast.Node) bool {
		switch n := n.(type) {
		case *goast.SelectorExpr: // x.err is a field
			goast.Inspect(n.X, rename)
			return false
		case *goast.KeyValueExpr: // a struct field key
			goast.Inspect(n.Value, rename)
			return false
		case *goast.Ident:
			if n.Name == "err" {
				n.Name = errVar
			}
		}
		return true
	}
	goast.Inspect(g, rename)
	return g
}

// failsCond lowers the condition f() fails as name to the init and the
// condition of a Go if.
func (l *lowerer) failsCond(f *ast.FailsExpr) (goast.Stmt, goast.Expr) {
	name := errVar
	if f.Name != nil {
		name = f.Name.Name
	}
	init := &goast.AssignStmt{Lhs: []goast.Expr{id(name)}, Tok: token.DEFINE, Rhs: []goast.Expr{placeholder("__pun_fails", l.expr(f.Call))}}
	return init, &goast.BinaryExpr{X: id(name), Op: token.NEQ, Y: id("nil")}
}

func isIdent(x ast.Expr, name string) bool {
	i, ok := x.(*ast.Ident)
	return ok && i.Name == name
}

// nameErr names the error variable of ? and fails in d: err, or err2, err3
// and so on when d already uses the name. Thus ? never changes a variable of
// the user.
func nameErr(d goast.Node) {
	used := map[string]bool{}
	var vars []*goast.Ident
	goast.Inspect(d, func(n goast.Node) bool {
		if x, ok := n.(*goast.Ident); ok {
			if x.Name == errVar {
				vars = append(vars, x)
			} else {
				used[x.Name] = true
			}
		}
		return true
	})
	name := "err"
	for i := 2; used[name]; i++ {
		name = fmt.Sprintf("err%d", i)
	}
	for _, v := range vars {
		v.Name = name
	}
}

// tryResults finishes err := __pun_try(f()) and err := __pun_fails(f())
// from pass 1. For ?, it adds a _ for each result of f before the error.
// fails accepts only a call that returns just an error.
func tryResults(a *goast.AssignStmt, info *types.Info, fset *token.FileSet) error {
	if len(a.Rhs) != 1 {
		return nil
	}
	call, isTry := placeholderArg(a.Rhs[0], "__pun_try")
	if !isTry {
		var ok bool
		if call, ok = placeholderArg(a.Rhs[0], "__pun_fails"); !ok {
			return nil
		}
	}
	a.Rhs[0] = call
	tuple, ok := info.TypeOf(call).(*types.Tuple)
	if !ok || tuple.Len() < 2 {
		return nil
	}
	if !isTry {
		return errorAt(fset, call, "fails needs a call that returns only an error; use ?, or assign the results and check err")
	}
	blanks := make([]goast.Expr, tuple.Len()-1)
	for i := range blanks {
		blanks[i] = id("_")
	}
	a.Lhs = append(blanks, a.Lhs...)
	return nil
}

// zeroValue replaces __pun_zero[T]() with the zero value of T, written as
// Go programmers write it: 0, "", false, nil, T{} or *new(T).
func zeroValue(x goast.Expr, info *types.Info, q types.Qualifier) goast.Expr {
	c, ok := x.(*goast.CallExpr)
	if !ok {
		return x
	}
	if ix, ok := c.Fun.(*goast.IndexExpr); !ok || !isGoIdent(ix.X, "__pun_zero") {
		return x
	}
	t := info.TypeOf(c)
	if t == nil {
		return x // the type check failed here; go build reports why
	}
	if _, ok := t.(*types.TypeParam); ok {
		return &goast.StarExpr{X: &goast.CallExpr{Fun: id("new"), Args: []goast.Expr{typeExpr(t, q, c.Pos())}}}
	}
	switch u := t.Underlying().(type) {
	case *types.Basic:
		switch {
		case u.Info()&types.IsBoolean != 0:
			return id("false")
		case u.Info()&types.IsString != 0:
			return &goast.BasicLit{Kind: token.STRING, Value: `""`}
		case u.Info()&types.IsNumeric != 0:
			return &goast.BasicLit{Kind: token.INT, Value: "0"}
		}
	case *types.Struct, *types.Array:
		return &goast.CompositeLit{Type: typeExpr(t, q, c.Pos())}
	}
	return id("nil")
}

func isGoIdent(x goast.Expr, name string) bool {
	i, ok := x.(*goast.Ident)
	return ok && i.Name == name
}
