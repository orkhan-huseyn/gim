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
  build   compile Gim files to a binary: gim build [files.gim]
  run     compile and run a program:     gim run [files.gim] [program args]
  test    run Gim package tests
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
	case "test", "fmt":
		fmt.Fprintf(stderr, "gim %s: not implemented yet\n", args[0])
		return 1
	default:
		fmt.Fprintf(stderr, "gim: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

// splitFiles returns the leading .gim arguments, or the .gim files of the
// current directory when there are none, and the remaining arguments.
func splitFiles(args []string) (files, rest []string) {
	n := 0
	for n < len(args) && strings.HasSuffix(args[n], ".gim") {
		n++
	}
	if n == 0 {
		files, _ = filepath.Glob("*.gim")
		return files, args
	}
	return args[:n], args[n:]
}
