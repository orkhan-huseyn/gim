package lower

import (
	goast "go/ast"
	"go/token"
	"go/types"
)

// genericCall writes the type arguments of a call to a generic function
// that Go cannot infer, when its result type matches t.
func genericCall(x goast.Expr, t types.Type, info *types.Info, q types.Qualifier) bool {
	c, ok := x.(*goast.CallExpr)
	if !ok {
		return false
	}
	var name *goast.Ident
	switch f := c.Fun.(type) {
	case *goast.Ident:
		name = f
	case *goast.SelectorExpr:
		name = f.Sel
	default:
		return false
	}
	if _, inferred := info.Instances[name]; inferred {
		return false
	}
	fn, _ := info.Uses[name].(*types.Func)
	if fn == nil {
		return false
	}
	sig := fn.Type().(*types.Signature)
	tparams := sig.TypeParams()
	if tparams.Len() == 0 || sig.Results().Len() != 1 {
		return false
	}
	m := map[*types.TypeParam]types.Type{}
	if !unify(sig.Results().At(0).Type(), t, m) {
		return false
	}
	var args []goast.Expr
	for i := 0; i < tparams.Len(); i++ {
		a := m[tparams.At(i)]
		if a == nil {
			return false
		}
		args = append(args, typeExpr(a, q, c.Lparen))
	}
	if len(args) == 1 {
		c.Fun = &goast.IndexExpr{X: c.Fun, Lbrack: c.Lparen, Index: args[0], Rbrack: c.Lparen}
	} else {
		c.Fun = &goast.IndexListExpr{X: c.Fun, Lbrack: c.Lparen, Indices: args, Rbrack: c.Lparen}
	}
	return true
}

// unify matches the type p, which can use type parameters, with the type a,
// and records in m the type that each type parameter stands for.
func unify(p, a types.Type, m map[*types.TypeParam]types.Type) bool {
	switch p := p.(type) {
	case *types.TypeParam:
		if old, ok := m[p]; ok {
			return types.Identical(old, a)
		}
		m[p] = a
		return true
	case *types.Named:
		an, ok := a.(*types.Named)
		if !ok || p.Origin() != an.Origin() || p.TypeArgs().Len() != an.TypeArgs().Len() {
			return false
		}
		for i := 0; i < p.TypeArgs().Len(); i++ {
			if !unify(p.TypeArgs().At(i), an.TypeArgs().At(i), m) {
				return false
			}
		}
		return true
	case *types.Pointer:
		ap, ok := a.(*types.Pointer)
		return ok && unify(p.Elem(), ap.Elem(), m)
	case *types.Slice:
		as, ok := a.(*types.Slice)
		return ok && unify(p.Elem(), as.Elem(), m)
	case *types.Array:
		aa, ok := a.(*types.Array)
		return ok && p.Len() == aa.Len() && unify(p.Elem(), aa.Elem(), m)
	case *types.Map:
		am, ok := a.(*types.Map)
		return ok && unify(p.Key(), am.Key(), m) && unify(p.Elem(), am.Elem(), m)
	case *types.Chan:
		ac, ok := a.(*types.Chan)
		return ok && p.Dir() == ac.Dir() && unify(p.Elem(), ac.Elem(), m)
	}
	return types.Identical(p, a)
}

// subst replaces the type parameters in t that m knows.
func subst(t types.Type, m map[*types.TypeParam]types.Type) types.Type {
	switch t := t.(type) {
	case *types.TypeParam:
		if r := m[t]; r != nil {
			return r
		}
	case *types.Pointer:
		return types.NewPointer(subst(t.Elem(), m))
	case *types.Slice:
		return types.NewSlice(subst(t.Elem(), m))
	case *types.Array:
		return types.NewArray(subst(t.Elem(), m), t.Len())
	case *types.Map:
		return types.NewMap(subst(t.Key(), m), subst(t.Elem(), m))
	case *types.Chan:
		return types.NewChan(t.Dir(), subst(t.Elem(), m))
	case *types.Signature:
		tuple := func(tu *types.Tuple) *types.Tuple {
			var vars []*types.Var
			for i := 0; i < tu.Len(); i++ {
				vars = append(vars, types.NewVar(token.NoPos, nil, "", subst(tu.At(i).Type(), m)))
			}
			return types.NewTuple(vars...)
		}
		return types.NewSignatureType(nil, nil, nil, tuple(t.Params()), tuple(t.Results()), t.Variadic())
	case *types.Named:
		if t.TypeArgs().Len() > 0 {
			var args []types.Type
			for i := 0; i < t.TypeArgs().Len(); i++ {
				args = append(args, subst(t.TypeArgs().At(i), m))
			}
			if inst, err := types.Instantiate(nil, t.Origin(), args, false); err == nil {
				return inst
			}
		}
	}
	return t
}

// hasTypeParam reports whether t still names a type parameter.
func hasTypeParam(t types.Type) bool {
	switch t := t.(type) {
	case *types.TypeParam:
		return true
	case *types.Pointer:
		return hasTypeParam(t.Elem())
	case *types.Slice:
		return hasTypeParam(t.Elem())
	case *types.Array:
		return hasTypeParam(t.Elem())
	case *types.Map:
		return hasTypeParam(t.Key()) || hasTypeParam(t.Elem())
	case *types.Chan:
		return hasTypeParam(t.Elem())
	case *types.Signature:
		return hasTypeParam(t.Params()) || hasTypeParam(t.Results())
	case *types.Tuple:
		for i := 0; i < t.Len(); i++ {
			if hasTypeParam(t.At(i).Type()) {
				return true
			}
		}
	case *types.Named:
		for i := 0; i < t.TypeArgs().Len(); i++ {
			if hasTypeParam(t.TypeArgs().At(i)) {
				return true
			}
		}
	}
	return false
}

// partialSig fills in the type parameters of the generic signature sig that
// the typed arguments of c give, as Go would if every argument had a type.
// skip reports the arguments to leave out, such as lambdas without types.
func partialSig(c *goast.CallExpr, sig *types.Signature, info *types.Info, skip func(goast.Expr) bool) *types.Signature {
	m := map[*types.TypeParam]types.Type{}
	for i, a := range c.Args {
		t := info.TypeOf(a)
		if skip(a) || t == nil || t == types.Typ[types.Invalid] || t == types.Typ[types.UntypedNil] {
			continue
		}
		if p := paramType(sig, i); p != nil {
			unify(p, types.Default(t), m)
		}
	}
	return subst(sig, m).(*types.Signature)
}
