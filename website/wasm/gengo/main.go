// Command gengo lowers each ../../examples/*.pun to ../go/<name>.go for the
// Go tab of the Examples page, gofmt-ed, with the //line comments that map
// it back to the Pun source.
//
//	go run ./gengo
package main

import (
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"

	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/lower"
	"github.com/orkhan-huseyn/pun/internal/parser"
)

func main() {
	paths, _ := filepath.Glob("../../examples/*.pun")
	if err := os.MkdirAll("../go", 0o755); err != nil {
		fail(err)
	}
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			fail(err)
		}
		name := filepath.Base(path)
		tree, err := parser.ParseFile(name, src)
		if err != nil {
			fail(err)
		}
		out, err := lower.Package([]*ast.File{tree}, []string{name}, lower.Config{})
		if err != nil {
			fail(err)
		}
		goSrc, err := format.Source(out[0])
		if err != nil {
			fail(fmt.Errorf("%s: %v", name, err))
		}
		dst := filepath.Join("../go", strings.TrimSuffix(name, ".pun")+".go")
		if err := os.WriteFile(dst, goSrc, 0o644); err != nil {
			fail(err)
		}
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
