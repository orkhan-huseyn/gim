package lower

import (
	goast "go/ast"
	"go/token"
	"go/types"

	"github.com/orkhan-huseyn/pun/internal/ast"
)

// Pass 1 writes a lambda as __pun_lambda(func(a __pun_T) { return x }), or
// __pun_blocklambda(func(a __pun_T) { ... }) for a block body. __pun_T is
// an unknown parameter type. For the type check, hideLambdas puts nil in
// place of each lambda with unknown types: nil fits any func type, so Go
// still infers the type arguments of slices.SortFunc(users, ...) from users.
const (
	lambdaMark      = "__pun_lambda"
	blockLambdaMark = "__pun_blocklambda"
	unknownType     = "__pun_T"
)

func (l *lowerer) lambda(x *ast.Lambda) goast.Expr {
	ft := &goast.FuncType{Params: &goast.FieldList{}}
	for _, p := range x.Params {
		var t goast.Expr = id(unknownType)
		if p.Type != nil {
			t = l.typ(p.Type)
		}
		ft.Params.List = append(ft.Params.List, &goast.Field{Names: []*goast.Ident{id(p.Name.Name)}, Type: t})
	}
	if x.Block != nil {
		return placeholder(blockLambdaMark, &goast.FuncLit{Type: ft, Body: l.funcBody(nil, x.Block)})
	}
	ret := &goast.ReturnStmt{Results: []goast.Expr{l.expr(x.Body)}}
	return placeholder(lambdaMark, &goast.FuncLit{Type: ft, Body: &goast.BlockStmt{List: []goast.Stmt{ret}}})
}

// lambdas gives types to the lambdas whose target type is known: a call
// argument, a typed var or an assignment. Without a target, a lambda whose
// parameters all have types gets its result type from its body. It reports
// whether it changed a file.
func lambdas(files []*goast.File, info *types.Info, pkg *types.Package, hidden map[*goast.Ident]goast.Expr) bool {
	changed := false
	for _, f := range files {
		q := fileQualifier(f, pkg)
		fill := func(x *goast.Expr, target types.Type) {
			name, _ := (*x).(*goast.Ident)
			if lit, block, ok := lambdaLit(hidden[name]); ok {
				if sig, _ := underlyingSig(target); sig != nil {
					if typed, complete := typeLambda(lit, block, sig, q); complete {
						*x, changed = lit, true
					} else if typed {
						*x, changed = hidden[name], true // still a lambda: ownSig gives the result
					}
				}
			}
		}
		goast.Inspect(f, func(n goast.Node) bool {
			switch n := n.(type) {
			case *goast.CallExpr:
				sig := callSig(n, info)
				if sig != nil && sig.TypeParams().Len() > 0 {
					// Go could not infer the type arguments, because some
					// lambdas have no types yet: use what the other
					// arguments give.
					sig = partialSig(n, sig, info, func(a goast.Expr) bool {
						name, ok := a.(*goast.Ident)
						return ok && hidden[name] != nil
					})
				}
				for i := range n.Args {
					fill(&n.Args[i], paramType(sig, i))
				}
			case *goast.ValueSpec:
				for i := range n.Values {
					if n.Type != nil {
						fill(&n.Values[i], info.TypeOf(n.Type))
					}
				}
			case *goast.AssignStmt:
				if n.Tok == token.ASSIGN && len(n.Lhs) == len(n.Rhs) {
					for i := range n.Rhs {
						fill(&n.Rhs[i], info.TypeOf(n.Lhs[i]))
					}
				}
			case *goast.CompositeLit:
				fillElements(n, info.TypeOf(n), func(x *goast.Expr, t types.Type, _ bool) { fill(x, t) })
			}
			return true
		})
		// The lambdas that are still hidden wait for the next round.
		replaceAll(f, func(x goast.Expr) goast.Expr {
			if name, ok := x.(*goast.Ident); ok && hidden[name] != nil {
				return hidden[name]
			}
			return x
		})
		// No target: a lambda with typed parameters types its own result.
		replaceAll(f, func(x goast.Expr) goast.Expr {
			lit, block, ok := lambdaLit(x)
			if !ok || !paramsTyped(lit) {
				return x
			}
			if sig, ok := ownSig(lit, block, info); ok {
				if _, complete := typeLambda(lit, block, sig, q); complete {
					changed = true
					return lit
				}
			}
			return x
		})
	}
	return changed
}

// hideLambdas puts a new nil in place of each lambda with an unknown
// parameter type, and returns the lambda of each nil.
func hideLambdas(files []*goast.File) map[*goast.Ident]goast.Expr {
	hidden := map[*goast.Ident]goast.Expr{}
	for _, f := range files {
		replaceAll(f, func(x goast.Expr) goast.Expr {
			if lit, _, ok := lambdaLit(x); ok && !paramsTyped(lit) {
				n := id("nil")
				hidden[n] = x
				return n
			}
			return x
		})
	}
	return hidden
}

// replaceAll calls f on every expression below n and stores the result.
func replaceAll(n goast.Node, f func(goast.Expr) goast.Expr) {
	goast.Inspect(n, func(n goast.Node) bool {
		if n != nil {
			replaceExprs(n, f)
		}
		return true
	})
}

// untypedLambda reports the first lambda that has no types after lambdas.
func untypedLambda(f *goast.File, fset *token.FileSet) error {
	var err error
	goast.Inspect(f, func(n goast.Node) bool {
		if x, ok := n.(goast.Expr); ok && err == nil {
			if _, _, ok := lambdaLit(x); ok {
				err = errorAt(fset, x, "cannot find the types of this lambda; write them, for example (x: int) -> x * 2")
			}
		}
		return err == nil
	})
	return err
}

// lambdaLit returns the func literal inside a lambda marker.
func lambdaLit(x goast.Expr) (lit *goast.FuncLit, block, ok bool) {
	for _, name := range []string{lambdaMark, blockLambdaMark} {
		if arg, ok := placeholderArg(x, name); ok {
			return arg.(*goast.FuncLit), name == blockLambdaMark, true
		}
	}
	return nil, false, false
}

// typeLambda writes the types of sig into lit and reports whether it wrote
// the parameter types and whether it wrote all types. Types that the lambda
// writes itself stay. An expression lambda with no result calls its expression
// instead of returning it.
//
// In a call of a generic function, sig can still name type parameters. If a
// parameter type does, typeLambda does nothing. If only a result type does,
// it writes the parameter types and leaves the result to ownSig, once the
// type check knows the type of the body: Map(xs, x -> x > 1) finds U = bool.
func typeLambda(lit *goast.FuncLit, block bool, sig *types.Signature, q types.Qualifier) (typed, complete bool) {
	params := lit.Type.Params.List
	if sig.Params().Len() != len(params) || sig.TypeParams().Len() > 0 {
		return false, false
	}
	for i, p := range params {
		if isUnknown(p.Type) && hasTypeParam(sig.Params().At(i).Type()) {
			return false, false
		}
	}
	for i, p := range params {
		if isUnknown(p.Type) {
			t := sig.Params().At(i).Type()
			p.Type = typeExpr(t, q, p.Pos())
			if sig.Variadic() && i == len(params)-1 {
				p.Type = &goast.Ellipsis{Elt: typeExpr(t.(*types.Slice).Elem(), q, p.Pos())}
			}
		}
	}
	if hasTypeParam(sig.Results()) {
		return true, false // ownSig gives the result once the body has a type
	}
	if sig.Results().Len() > 0 {
		lit.Type.Results = &goast.FieldList{}
		for i := 0; i < sig.Results().Len(); i++ {
			lit.Type.Results.List = append(lit.Type.Results.List, &goast.Field{Type: typeExpr(sig.Results().At(i).Type(), q, lit.Pos())})
		}
	} else if !block {
		ret := lit.Body.List[0].(*goast.ReturnStmt)
		lit.Body.List[0] = &goast.ExprStmt{X: ret.Results[0]}
	}
	return true, true
}

// ownSig is the signature of a lambda with typed parameters and no target:
// an expression lambda returns the type of its expression, and a block
// lambda the types of its first return with results.
func ownSig(lit *goast.FuncLit, block bool, info *types.Info) (*types.Signature, bool) {
	var params []*types.Var
	for _, p := range lit.Type.Params.List {
		t := info.TypeOf(p.Type)
		if t == nil {
			return nil, false
		}
		params = append(params, types.NewVar(token.NoPos, nil, "", t))
	}
	var results []*types.Var
	var ret *goast.ReturnStmt
	if block {
		ret = blockReturn(lit.Body)
	} else {
		ret = lit.Body.List[0].(*goast.ReturnStmt)
	}
	if ret != nil {
		t := info.TypeOf(ret.Results[0])
		if t == nil {
			return nil, false
		}
		if tuple, ok := t.(*types.Tuple); ok {
			for i := 0; i < tuple.Len(); i++ {
				results = append(results, tuple.At(i))
			}
		} else {
			results = append(results, types.NewVar(token.NoPos, nil, "", types.Default(t)))
		}
	}
	return types.NewSignatureType(nil, nil, nil, types.NewTuple(params...), types.NewTuple(results...), false), true
}

// blockReturn is the first return statement with results in a block
// lambda, outside nested function literals, or nil.
func blockReturn(body *goast.BlockStmt) *goast.ReturnStmt {
	var ret *goast.ReturnStmt
	goast.Inspect(body, func(n goast.Node) bool {
		switch n := n.(type) {
		case *goast.FuncLit:
			return false
		case *goast.ReturnStmt:
			if ret == nil && len(n.Results) > 0 {
				ret = n
			}
		}
		return ret == nil
	})
	return ret
}

// callSig is the signature of the function c calls, with the type
// arguments of a generic function filled in, or nil.
func callSig(c *goast.CallExpr, info *types.Info) *types.Signature {
	fun := c.Fun
	for {
		switch f := fun.(type) {
		case *goast.ParenExpr:
			fun = f.X
			continue
		case *goast.IndexExpr:
			fun = f.X
			continue
		case *goast.IndexListExpr:
			fun = f.X
			continue
		case *goast.SelectorExpr:
			fun = f.Sel
			continue
		}
		break
	}
	if name, ok := fun.(*goast.Ident); ok {
		if inst, ok := info.Instances[name]; ok {
			sig, _ := inst.Type.(*types.Signature)
			return sig
		}
	}
	sig, _ := underlyingSig(info.TypeOf(c.Fun))
	return sig
}

// paramType is the type of argument i of a call to sig, or nil.
func paramType(sig *types.Signature, i int) types.Type {
	if sig == nil || sig.Params().Len() == 0 {
		return nil
	}
	n := sig.Params().Len()
	if sig.Variadic() && i >= n-1 {
		return sig.Params().At(n - 1).Type().(*types.Slice).Elem()
	}
	if i >= n {
		return nil
	}
	return sig.Params().At(i).Type()
}

func underlyingSig(t types.Type) (*types.Signature, bool) {
	if t == nil {
		return nil, false
	}
	sig, ok := t.Underlying().(*types.Signature)
	return sig, ok
}

func isUnknown(t goast.Expr) bool {
	name, ok := t.(*goast.Ident)
	return ok && name.Name == unknownType
}

func paramsTyped(lit *goast.FuncLit) bool {
	for _, p := range lit.Type.Params.List {
		if isUnknown(p.Type) {
			return false
		}
	}
	return true
}
