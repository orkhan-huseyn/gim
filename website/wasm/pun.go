// Command wasm is the Pun compiler of the playground. Built to WebAssembly,
// it runs in the browser next to Go's own compiler and linker:
//
//	pun.wasm <pkg dir> <in.pun> <out.go>
//
// It lowers in.pun to out.go, finding the types of imported standard library
// packages in the archives <pkg dir>/<import path>.a.
package main

import (
	"fmt"
	"go/importer"
	"go/token"
	"io"
	"os"
	"path/filepath"

	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/lower"
	"github.com/orkhan-huseyn/pun/internal/parser"
)

func main() {
	if len(os.Args) != 4 {
		fmt.Fprintln(os.Stderr, "usage: pun.wasm <pkg dir> <in.pun> <out.go>")
		os.Exit(2)
	}
	if err := lowerFile(os.Args[1], os.Args[2], os.Args[3]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func lowerFile(pkgDir, in, out string) error {
	src, err := os.ReadFile(in)
	if err != nil {
		return err
	}
	name := filepath.Base(in)
	tree, err := parser.ParseFile(name, src)
	if err != nil {
		return err
	}
	lookup := func(path string) (io.ReadCloser, error) {
		return os.Open(filepath.Join(pkgDir, path+".a"))
	}
	cfg := lower.Config{Importer: importer.ForCompiler(token.NewFileSet(), "gc", lookup)}
	goSrcs, err := lower.Package([]*ast.File{tree}, []string{name}, cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(out, goSrcs[0], 0o644)
}
