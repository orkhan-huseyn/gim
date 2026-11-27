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

	"github.com/orkhan-huseyn/gim/internal/ast"
	"github.com/orkhan-huseyn/gim/internal/lexer"
)

// placeholders declares the functions that pass 1 calls where it needs type
// information. The file exists only for the type check; pass 2 replaces every
// call. Each function returns its argument, so its argument gets a type.
const placeholders = `package main

func __gim_iter[T any](x T) T { return x }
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

// Package lowers the files of one package to Go source (docs/plan.md §4.3):
// pass 1, a type check with go/types, then pass 2. names are the .gim paths
// written in errors and //line comments.
func Package(files []*ast.File, names []string) ([][]byte, error) {
	structs := StructNames(files...)
	fset := token.NewFileSet()
	var gofiles []*goast.File
	for i, f := range files {
		src, err := file(f, names[i], structs)
		if err != nil {
			return nil, err
		}
		gf, err := parser.ParseFile(fset, names[i]+".go", src, parser.ParseComments)
		if err != nil {
			return nil, fmt.Errorf("internal error: generated Go does not parse: %v", err)
		}
		gofiles = append(gofiles, gf)
	}
	ph, err := parser.ParseFile(fset, "gim_placeholders.go", placeholders, 0)
	if err != nil {
		panic(err)
	}
	info := &types.Info{Types: map[goast.Expr]types.TypeAndValue{}}
	// Errors are ignored here: pass 1 output can be wrong where pass 2 has not
	// filled in the types yet, and go build reports the real errors later.
	conf := types.Config{Importer: importer.Default(), Error: func(error) {}}
	conf.Check("main", fset, append(gofiles, ph), info)

	out := make([][]byte, len(gofiles))
	for i, gf := range gofiles {
		if err := pass2(gf, info, fset); err != nil {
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
func pass2(f *goast.File, info *types.Info, fset *token.FileSet) (err error) {
	goast.Inspect(f, func(n goast.Node) bool {
		r, ok := n.(*goast.RangeStmt)
		if !ok || err != nil {
			return err == nil
		}
		arg, ok := placeholderArg(r.X, "__gim_iter")
		if !ok {
			return true
		}
		r.X = arg
		t := info.TypeOf(arg)
		if t == nil {
			return true // the type check failed here; go build reports why
		}
		switch u := t.Underlying().(type) {
		case *types.Map, *types.Chan, *types.Signature:
			// A dict gives its keys, a channel its values, an iterator its values.
			r.Key, r.Value = r.Value, nil
		case *types.Basic:
			if u.Info()&types.IsInteger != 0 {
				err = errorAt(fset, arg, "cannot iterate over %s; use range(n)", t)
			}
		}
		return true
	})
	return err
}

func errorAt(fset *token.FileSet, n goast.Node, format string, args ...any) error {
	p := fset.Position(n.Pos())
	return &lexer.Error{File: p.Filename, Line: p.Line, Col: p.Column, Msg: fmt.Sprintf(format, args...)}
}
