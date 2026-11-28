// Command gim compiles Gim source to Go and drives the Go toolchain.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/orkhan-huseyn/gim/internal/build"
)

const usage = `Usage: gim <command> [arguments]

Commands:
  build   compile a program to a binary:  gim build [files.gim | dir]
  run     compile and run a program:      gim run [files.gim | dir] [program args]

In a directory tree with a gim.mod, gim builds the package of the directory
as part of the module, and Gim packages can import each other.
  test    run the tests of a package:   gim test [dir | dir/...] [go test flags]
  fmt     format Gim source files
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	case "build", "run":
		files, rest := splitFiles(args[1:])
		if len(files) == 0 {
			fmt.Fprintln(stderr, "gim: no .gim files")
			return 1
		}
		if args[0] == "build" {
			out := strings.TrimSuffix(filepath.Base(files[0]), ".gim")
			if abs, err := filepath.Abs(filepath.Dir(files[0])); err == nil && fromDir(args[1:]) {
				out = filepath.Base(abs)
			}
			if runtime.GOOS == "windows" {
				out += ".exe"
			}
			if err := build.Build(files, out, stderr); err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			return 0
		}
		code, err := build.Run(files, rest, os.Stdin, stdout, stderr)
		if err != nil {
			fmt.Fprintln(stderr, err)
		}
		return code
	case "test":
		dir, flags := ".", args[1:]
		if len(flags) > 0 && (isDir(flags[0]) || strings.HasSuffix(flags[0], "...")) {
			dir, flags = flags[0], flags[1:]
		}
		code, err := build.Test(dir, flags, stdout)
		if err != nil {
			fmt.Fprintln(stderr, err)
		}
		return code
	case "fmt":
		fmt.Fprintf(stderr, "gim %s: not implemented yet\n", args[0])
		return 1
	default:
		fmt.Fprintf(stderr, "gim: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

// splitFiles returns the leading .gim arguments, or the .gim files of the
// directory named by the first argument, or of the current directory, and
// the remaining arguments.
func splitFiles(args []string) (files, rest []string) {
	n := 0
	for n < len(args) && strings.HasSuffix(args[n], ".gim") {
		n++
	}
	if n > 0 {
		return args[:n], args[n:]
	}
	dir := "."
	if len(args) > 0 && isDir(args[0]) {
		dir, args = args[0], args[1:]
	}
	all, _ := filepath.Glob(filepath.Join(dir, "*.gim"))
	for _, f := range all {
		if !strings.HasSuffix(f, "_test.gim") {
			files = append(files, f)
		}
	}
	return files, args
}

// fromDir reports whether the files of args come from a directory, so the
// binary is named after the directory.
func fromDir(args []string) bool {
	return len(args) == 0 || !strings.HasSuffix(args[0], ".gim")
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}
