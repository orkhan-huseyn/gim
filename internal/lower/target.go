package lower

import (
	goast "go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// arrayMark wraps the slice literal of array([...]) until its element type
// is known; targets then writes [...]T{...}.
const arrayMark = "__pun_array"

// targets gives types to expressions that take them from their target: a
// typed var, an assignment, a struct field, an element of a typed literal or
// a return. In those places
//
//   - a slice or dict literal gets the target type: [1, 2] is []float64{1, 2},
//   - a comprehension builds the target type,
//   - a call of a generic function gets its type arguments from the target:
//     NewStack() is NewStack[string]().
//
// An empty literal also takes the type of a call argument. targets also
// finishes array([...]) once the element type is known. It reports whether
// it changed a file.
func targets(files []*goast.File, info *types.Info, pkg *types.Package) bool {
	changed := false
	for _, f := range files {
		q := fileQualifier(f, pkg)
		var fill func(x *goast.Expr, target types.Type, emptyOnly bool)
		fill = func(x *goast.Expr, target types.Type, emptyOnly bool) {
			// A type with an invalid part (a name not yet resolved) has no Go spelling.
			if target == nil || strings.Contains(types.TypeString(target, nil), "invalid type") {
				return
			}
			if lit, ok := typedLit(*x, target, q, emptyOnly, fill); ok {
				*x, changed = lit, true
				return
			}
			if emptyOnly {
				return
			}
			if markComp(*x, target, q) || genericCall(*x, target, info, q) {
				changed = true
			}
		}
		goast.Inspect(f, func(n goast.Node) bool {
			switch n := n.(type) {
			case *goast.ValueSpec:
				if n.Type != nil {
					for i := range n.Values {
						fill(&n.Values[i], info.TypeOf(n.Type), false)
					}
				}
			case *goast.AssignStmt:
				if n.Tok == token.ASSIGN && len(n.Lhs) == len(n.Rhs) {
					for i := range n.Rhs {
						fill(&n.Rhs[i], info.TypeOf(n.Lhs[i]), false)
					}
				}
			case *goast.CompositeLit:
				fillElements(n, info.TypeOf(n), fill)
			case *goast.CallExpr:
				sig := callSig(n, info)
				if sig != nil && sig.TypeParams().Len() > 0 {
					break // generic and not inferred: its parameter types name type parameters
				}
				for i := range n.Args {
					fill(&n.Args[i], paramType(sig, i), true)
				}
			case *goast.FuncDecl:
				fillReturns(n.Type, n.Body, info, fill)
			case *goast.FuncLit:
				fillReturns(n.Type, n.Body, info, fill)
			}
			return true
		})
		replaceAll(f, func(x goast.Expr) goast.Expr {
			if arr, ok := arrayLit(x, info, q); ok {
				changed = true
				return arr
			}
			return x
		})
	}
	return changed
}

// fillElements fills the fields of a struct literal and the elements of a
// slice, array or dict literal of type t.
func fillElements(cl *goast.CompositeLit, t types.Type, fill func(*goast.Expr, types.Type, bool)) {
	if t == nil {
		return
	}
	switch u := t.Underlying().(type) {
	case *types.Struct:
		for i, e := range cl.Elts {
			if kv, ok := e.(*goast.KeyValueExpr); ok {
				if name, ok := kv.Key.(*goast.Ident); ok {
					fill(&kv.Value, fieldType(u, name.Name), false)
				}
			} else if i < u.NumFields() {
				fill(&cl.Elts[i], u.Field(i).Type(), false)
			}
		}
	case *types.Slice, *types.Array, *types.Map:
		var key, elem types.Type
		switch u := u.(type) {
		case *types.Slice:
			elem = u.Elem()
		case *types.Array:
			elem = u.Elem()
		case *types.Map:
			key, elem = u.Key(), u.Elem()
		}
		for i, e := range cl.Elts {
			if kv, ok := e.(*goast.KeyValueExpr); ok {
				fill(&kv.Key, key, false)
				fill(&kv.Value, elem, false)
			} else {
				fill(&cl.Elts[i], elem, false)
			}
		}
	}
}

func fieldType(s *types.Struct, name string) types.Type {
	for i := 0; i < s.NumFields(); i++ {
		if s.Field(i).Name() == name {
			return s.Field(i).Type()
		}
	}
	return nil
}

// fillReturns fills the results of the return statements of one function
// with its result types. Returns of nested function literals are left to
// their own call.
func fillReturns(ft *goast.FuncType, body *goast.BlockStmt, info *types.Info, fill func(*goast.Expr, types.Type, bool)) {
	if ft.Results == nil || body == nil {
		return
	}
	var results []types.Type
	for _, field := range ft.Results.List {
		n := max(len(field.Names), 1)
		for range n {
			results = append(results, info.TypeOf(field.Type))
		}
	}
	goast.Inspect(body, func(n goast.Node) bool {
		switch n := n.(type) {
		case *goast.FuncLit:
			return false
		case *goast.ReturnStmt:
			if len(n.Results) == len(results) {
				for i := range n.Results {
					fill(&n.Results[i], results[i], false)
				}
			}
		}
		return true
	})
}

// typedLit writes a slice or dict literal placeholder as a Go literal of
// type t. Its elements are filled with the element types of t. With
// emptyOnly, only an empty literal is written.
func typedLit(x goast.Expr, t types.Type, q types.Qualifier, emptyOnly bool, fill func(*goast.Expr, types.Type, bool)) (goast.Expr, bool) {
	c, ok := x.(*goast.CallExpr)
	if !ok {
		return nil, false
	}
	fn, _ := c.Fun.(*goast.Ident)
	if fn == nil {
		return nil, false
	}
	cl := &goast.CompositeLit{Lbrace: c.Lparen, Rbrace: c.Rparen}
	switch u := t.Underlying().(type) {
	case *types.Slice, *types.Array:
		if fn.Name != "__pun_slice" || emptyOnly && len(c.Args) > 0 {
			return nil, false
		}
		elem := u.(interface{ Elem() types.Type }).Elem()
		for i := range c.Args {
			fill(&c.Args[i], elem, false)
		}
		cl.Elts = c.Args
	case *types.Map:
		if fn.Name != "__pun_dict" {
			return nil, false
		}
		keys, vals := c.Args[0].(*goast.CallExpr).Args, c.Args[1].(*goast.CallExpr).Args
		if emptyOnly && len(keys) > 0 {
			return nil, false
		}
		for i := range keys {
			fill(&keys[i], u.Key(), false)
			fill(&vals[i], u.Elem(), false)
			cl.Elts = append(cl.Elts, &goast.KeyValueExpr{Key: keys[i], Colon: keys[i].End(), Value: vals[i]})
		}
	default:
		return nil, false
	}
	// Written only now: the qualifier imports the packages a type names.
	cl.Type = typeExpr(t, q, c.Pos())
	return cl, true
}

// markComp gives a comprehension the target type t: its placeholder gets the
// type as a second argument, written as a string, which comps then uses.
func markComp(x goast.Expr, t types.Type, q types.Qualifier) bool {
	_, dict, ok := compLit(x)
	if !ok || len(x.(*goast.CallExpr).Args) != 1 {
		return false
	}
	switch t.Underlying().(type) {
	case *types.Slice:
		if dict {
			return false
		}
	case *types.Map:
		if !dict {
			return false
		}
	default:
		return false
	}
	c := x.(*goast.CallExpr)
	c.Args = append(c.Args, &goast.BasicLit{ValuePos: c.Rparen, Kind: token.STRING, Value: strconv.Quote(types.TypeString(t, q))})
	return true
}

// arrayLit writes array([...]) as [...]T{...} once the type of the slice
// literal inside is known.
func arrayLit(x goast.Expr, info *types.Info, q types.Qualifier) (goast.Expr, bool) {
	arg, ok := placeholderArg(x, arrayMark)
	if !ok {
		return nil, false
	}
	s, ok := info.TypeOf(arg).(*types.Slice)
	if !ok {
		return nil, false
	}
	c := arg.(*goast.CallExpr)
	return &goast.CompositeLit{
		Type:   &goast.ArrayType{Lbrack: c.Lparen, Len: &goast.Ellipsis{Ellipsis: c.Lparen}, Elt: typeExpr(s.Elem(), q, c.Lparen)},
		Lbrace: c.Lparen, Elts: c.Args, Rbrace: c.Rparen,
	}, true
}
