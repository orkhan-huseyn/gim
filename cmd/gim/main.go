// Command gim compiles Gim source to Go and drives the Go toolchain.
package main

import (
	"fmt"
	"io"
	"os"
)

const usage = `Usage: gim <command> [arguments]

Commands:
  build   compile Gim packages to a binary
  run     compile and run a Gim program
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
	case "build", "run", "test", "fmt":
		// shortcut: commands are stubs until the compiler pipeline exists (Phase 1).
		fmt.Fprintf(stderr, "gim %s: not implemented yet\n", args[0])
		return 1
	default:
		fmt.Fprintf(stderr, "gim: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}
