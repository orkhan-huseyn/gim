package lower

import (
	"bytes"
	"fmt"
	goast "go/ast"
	"go/format"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"reflect"
	"strconv"
	"strings"

	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/lexer"
)

// placeholders declares the functions that pass 1 calls where it needs type
// information. The file exists only for the type check; pass 2 replaces every
// call. Each function returns its argument, so its argument gets a type.
const placeholders = `
func __pun_iter[T any](x T) T { return x }
func __pun_slice[T any](xs ...T) []T { return xs }
func __pun_array[T any](xs []T) []T { return xs }
func __pun_dict[K comparable, V any](k []K, v []V) map[K]V { return nil }
func __pun_fmt(format string) string { return format }
func __pun_zero[T any]() (z T) { return }
func __pun_try(...any) error { return nil }
func __pun_fails(...any) error { return nil }
func __pun_in(x, xs any) bool { return false }
func __pun_toset(xs any) any { return nil }
`

func placeholder(name string, args ...goast.Expr) goast.Expr {
	return &goast.CallExpr{Fun: id(name), Args: args}
}

// placeholderArg returns the argument of a call to the placeholder name.
func placeholderArg(x goast.Expr, name string) (goast.Expr, bool) {
	c, ok := x.(*goast.CallExpr)
	if !ok {
		return nil, false
	}
	if fn, ok := c.Fun.(*goast.Ident); !ok || fn.Name != name {
		return nil, false
	}
	return c.Args[0], true
}

// Config describes the package that Package lowers. The zero Config is a
// package main that imports only the standard library.
type Config struct {
	Name     string         // package name; "" is main
	Path     string         // import path; "" is the name
	Importer types.Importer // finds imported packages; nil is importer.Default()
	GoFiles  []string       // .go files of the package, read for their declarations
	Farhad   bool           // Farhad mode: -b on a bool b is -1 if b is true, else 0
}

// Package lowers the files of one package to Go source: pass 1, a type check
// with go/types, then pass 2. names are the .pun paths written in errors and
// //line comments.
func Package(files []*ast.File, names []string, cfg Config) ([][]byte, error) {
	if cfg.Name == "" {
		cfg.Name = "main"
	}
	if cfg.Path == "" {
		cfg.Path = cfg.Name
	}
	if cfg.Importer == nil {
		cfg.Importer = importer.Default()
	}
	fset := token.NewFileSet()
	var goSrcs []*goast.File
	for _, name := range cfg.GoFiles {
		gf, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			return nil, err
		}
		if gf.Name.Name == cfg.Name { // not an external _test package
			goSrcs = append(goSrcs, gf)
		}
	}
	decls := packageDecls(cfg, goSrcs, files...)
	var gofiles []*goast.File
	for i, f := range files {
		src, err := file(f, names[i], decls)
		if err != nil {
			return nil, err
		}
		gf, err := parser.ParseFile(fset, names[i]+".go", src, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("internal error: generated Go does not parse: %v", err)
		}
		gofiles = append(gofiles, gf)
	}
	ph, err := parser.ParseFile(fset, "pun_placeholders.go", "package "+cfg.Name+"\n"+placeholders, 0)
	if err != nil {
		panic(err)
	}
	// Errors are ignored here: pass 1 output can be wrong where pass 2 has not
	// filled in the types yet, and go build reports the real errors later.
	conf := types.Config{Importer: cfg.Importer, Error: func(error) {}}
	var info *types.Info
	var pkg *types.Package
	var hidden map[*goast.Ident]goast.Expr
	check := func() {
		hidden = hideLambdas(gofiles)
		info = &types.Info{Types: map[goast.Expr]types.TypeAndValue{}, Instances: map[*goast.Ident]types.Instance{}, Uses: map[*goast.Ident]types.Object{}}
		pkg, _ = conf.Check(cfg.Path, fset, append(append(gofiles, goSrcs...), ph), info)
	}
	check()
	// Literals, lambdas and generic calls get their types from their
	// targets, and comprehensions from their targets or elements. One inside
	// another can need a second round, after the inner or outer one has types.
	for {
		changed := targets(gofiles, info, pkg)
		changed = lambdas(gofiles, info, pkg, hidden) || changed
		changed = sets(gofiles, info, pkg) || changed
		if !comps(gofiles, info, pkg) && !changed {
			break
		}
		for i, gf := range gofiles {
			var buf bytes.Buffer
			if err := format.Node(&buf, fset, gf); err != nil {
				return nil, err
			}
			if gofiles[i], err = parser.ParseFile(fset, names[i]+".go", buf.Bytes(), parser.ParseComments); err != nil {
				return nil, fmt.Errorf("internal error: generated Go does not parse: %v", err)
			}
		}
		check()
	}
	for _, gf := range gofiles {
		if err := untypedLambda(gf, fset); err != nil {
			return nil, err
		}
		if err := untypedComp(gf, fset); err != nil {
			return nil, err
		}
	}

	out := make([][]byte, len(gofiles))
	for i, gf := range gofiles {
		if err := pass2(gf, info, fset, pkg, cfg.Farhad); err != nil {
			return nil, err
		}
		var buf bytes.Buffer
		if err := format.Node(&buf, fset, gf); err != nil {
			return nil, err
		}
		out[i] = buf.Bytes()
	}
	return out, nil
}

// pass2 replaces the placeholder calls of pass 1 using type information.
func pass2(f *goast.File, info *types.Info, fset *token.FileSet, pkg *types.Package, farhad bool) (err error) {
	qualifier := fileQualifier(f, pkg)
	lit := func(x goast.Expr) goast.Expr {
		c, ok := x.(*goast.CallExpr)
		if !ok || err != nil {
			return x
		}
		fn, _ := c.Fun.(*goast.Ident)
		if fn == nil || fn.Name != "__pun_slice" && fn.Name != "__pun_dict" {
			return x
		}
		t := info.TypeOf(c)
		if t == nil || strings.Contains(types.TypeString(t, nil), "invalid type") {
			switch {
			case fn.Name == "__pun_slice" && len(c.Args) == 0:
				err = errorAt(fset, c, "an empty slice needs a type, for example slice[int]()")
			case fn.Name == "__pun_dict" && len(c.Args[0].(*goast.CallExpr).Args) == 0:
				err = errorAt(fset, c, "an empty dict needs a type, for example dict[str, int]()")
			default:
				err = errorAt(fset, c, "cannot find the element type of this literal; write its type, for example slice[any]([...])")
			}
			return x
		}
		cl := &goast.CompositeLit{Type: typeExpr(t, qualifier, c.Pos()), Lbrace: c.Lparen, Rbrace: c.Rparen}
		if fn.Name == "__pun_slice" {
			cl.Elts = c.Args
			return cl
		}
		keys, vals := c.Args[0].(*goast.CallExpr).Args, c.Args[1].(*goast.CallExpr).Args
		for i := range keys {
			cl.Elts = append(cl.Elts, &goast.KeyValueExpr{Key: keys[i], Colon: keys[i].End(), Value: vals[i]})
		}
		return cl
	}
	goast.Inspect(f, func(n goast.Node) bool {
		if n == nil || err != nil {
			return err == nil
		}
		if r, ok := n.(*goast.RangeStmt); ok {
			err = rangeStmt(r, info, fset)
		}
		if s, ok := n.(*goast.IfStmt); ok {
			ifIn(s, info)
		}
		if a, ok := n.(*goast.AssignStmt); ok && err == nil {
			err = tryResults(a, info, fset)
		}
		if x, ok := n.(goast.Expr); ok && err == nil {
			if _, ok := placeholderArg(x, arrayMark); ok {
				err = errorAt(fset, x, "cannot find the element type of this array; write its type, for example array[int, 3]([...])")
			}
			if _, ok := placeholderArg(x, toSetMark); ok {
				err = errorAt(fset, x, "set takes a slice, array, dict, channel or iterator")
			}
		}
		if c, ok := n.(*goast.CallExpr); ok {
			wrapErrors(c, info)
		}
		// Children are replaced before Inspect visits them, so nested
		// literals are replaced too.
		replaceExprs(n, func(x goast.Expr) goast.Expr {
			x, e := setIn(x, f, info, fset)
			if err == nil {
				err = e
			}
			x, e = negBool(x, info, fset, farhad)
			if err == nil {
				err = e
			}
			return lit(zeroValue(x, info, qualifier))
		})
		return true
	})
	return err
}

// fileQualifier writes types with the names f imports packages under. A type
// from a package that f does not import, such as fs.FileInfo for the
// parameter of a filepath.Walk callback, imports that package in f.
// shortcut: a local name equal to the package name hides the import; pick a free alias if that happens.
func fileQualifier(f *goast.File, pkg *types.Package) types.Qualifier {
	names := map[string]string{}
	for _, im := range f.Imports {
		path, _ := strconv.Unquote(im.Path.Value)
		names[path] = ""
		if im.Name != nil {
			names[path] = im.Name.Name
		}
	}
	return func(p *types.Package) string {
		if p == pkg {
			return ""
		}
		n, ok := names[p.Path()]
		if !ok {
			addImport(f, p.Path())
			names[p.Path()] = ""
		}
		if n != "" {
			return n
		}
		return p.Name()
	}
}

// rangeStmt removes the __pun_iter placeholder of a for loop.
func rangeStmt(r *goast.RangeStmt, info *types.Info, fset *token.FileSet) error {
	arg, ok := placeholderArg(r.X, "__pun_iter")
	if !ok {
		return nil
	}
	r.X = arg
	t := info.TypeOf(arg)
	if t == nil {
		return nil // the type check failed here; go build reports why
	}
	switch u := t.Underlying().(type) {
	case *types.Map, *types.Chan, *types.Signature:
		// A dict gives its keys, a channel its values, an iterator its values.
		r.Key, r.Value = r.Value, nil
	case *types.Basic:
		if u.Info()&types.IsInteger != 0 {
			return errorAt(fset, arg, "cannot iterate over %s; use range(n)", t)
		}
	}
	return nil
}

var (
	exprType  = reflect.TypeOf((*goast.Expr)(nil)).Elem()
	exprsType = reflect.TypeOf([]goast.Expr(nil))
	posType   = reflect.TypeOf(token.NoPos)
)

// replaceExprs calls f on each child expression of n held in a field of type
// goast.Expr or []goast.Expr, and stores the result in its place.
func replaceExprs(n goast.Node, f func(goast.Expr) goast.Expr) {
	v := reflect.ValueOf(n).Elem()
	for i := 0; i < v.NumField(); i++ {
		fv := v.Field(i)
		switch {
		case fv.Type() == exprType && !fv.IsNil():
			fv.Set(reflect.ValueOf(f(fv.Interface().(goast.Expr))))
		case fv.Type() == exprsType:
			xs := fv.Interface().([]goast.Expr)
			for j := range xs {
				xs[j] = f(xs[j])
			}
		}
	}
}

// typeExpr returns t as a Go type expression with every position at pos.
func typeExpr(t types.Type, q types.Qualifier, pos token.Pos) goast.Expr {
	return parseTypeAt(types.TypeString(t, q), pos)
}

// parseTypeAt parses the Go type src, which a types.TypeString wrote, and
// puts every position of the result at pos.
func parseTypeAt(src string, pos token.Pos) goast.Expr {
	x, err := parser.ParseExpr(src)
	if err != nil {
		panic(err) // TypeString always writes valid Go
	}
	goast.Inspect(x, func(n goast.Node) bool {
		if n != nil {
			v := reflect.ValueOf(n).Elem()
			for i := 0; i < v.NumField(); i++ {
				if f := v.Field(i); f.Type() == posType && f.Int() != 0 {
					f.SetInt(int64(pos))
				}
			}
		}
		return true
	})
	return x
}

// negBool lowers -b on a bool b. Go has no bool to int conversion, so it is
// an error unless Farhad mode makes it the mask -1 for true and 0 for false.
func negBool(x goast.Expr, info *types.Info, fset *token.FileSet, farhad bool) (goast.Expr, error) {
	u, ok := x.(*goast.UnaryExpr)
	if !ok || u.Op != token.SUB {
		return x, nil
	}
	if b, ok := info.TypeOf(u.X).(*types.Basic); !ok || b.Info()&types.IsBoolean == 0 {
		return x, nil
	}
	if !farhad {
		return x, errorAt(fset, u, "cannot negate bool (%s)\n    hint: run with --farhad to treat bools as -1/0", types.ExprString(goast.Unparen(u.X)))
	}
	// The Go compiler inlines the literal and compiles it without a branch.
	// shortcut: the mask is always int; type it from its context if Farhad needs int64.
	return &goast.CallExpr{Fun: &goast.FuncLit{
		Type: &goast.FuncType{Params: &goast.FieldList{}, Results: &goast.FieldList{List: []*goast.Field{{Type: id("int")}}}},
		Body: &goast.BlockStmt{List: []goast.Stmt{
			&goast.IfStmt{Cond: u.X, Body: &goast.BlockStmt{List: []goast.Stmt{&goast.ReturnStmt{Results: []goast.Expr{&goast.BasicLit{Kind: token.INT, Value: "-1"}}}}}},
			&goast.ReturnStmt{Results: []goast.Expr{&goast.BasicLit{Kind: token.INT, Value: "0"}}},
		}},
	}}, nil
}

func errorAt(fset *token.FileSet, n goast.Node, format string, args ...any) error {
	p := fset.Position(n.Pos())
	return &lexer.Error{File: p.Filename, Line: p.Line, Col: p.Column, Msg: fmt.Sprintf(format, args...)}
}
