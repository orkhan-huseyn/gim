// Package build compiles Gim files to Go in a .gim-cache directory and runs
// the Go toolchain on them (docs/plan.md §4.2).
package build

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/orkhan-huseyn/gim/internal/lexer"
	"github.com/orkhan-huseyn/gim/internal/lower"
	"github.com/orkhan-huseyn/gim/internal/parser"
)

// Prepare lowers files into .gim-cache next to them, writes a go.mod, and
// returns the cache directory. All files must be in one directory.
func Prepare(files []string) (string, error) {
	if len(files) == 0 {
		return "", errors.New("no .gim files")
	}
	dir := filepath.Dir(files[0])
	cache := filepath.Join(dir, ".gim-cache")
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return "", err
	}
	stale, _ := filepath.Glob(filepath.Join(cache, "*.go"))
	for _, f := range stale {
		os.Remove(f)
	}
	for _, f := range files {
		if filepath.Dir(f) != dir {
			return "", fmt.Errorf("%s: all files must be in one directory", f)
		}
		src, err := os.ReadFile(f)
		if err != nil {
			return "", err
		}
		tree, err := parser.ParseFile(f, src)
		if err != nil {
			return "", err
		}
		abs, err := filepath.Abs(f)
		if err != nil {
			return "", err
		}
		goSrc, err := lower.File(tree, abs)
		var lexErr *lexer.Error
		if errors.As(err, &lexErr) {
			lexErr.File = f // report the path as the user wrote it
		}
		if err != nil {
			return "", err
		}
		out := filepath.Join(cache, strings.TrimSuffix(filepath.Base(f), ".gim")+".go")
		if err := os.WriteFile(out, goSrc, 0o644); err != nil {
			return "", err
		}
	}
	// shortcut: a fixed module file until gim.mod exists (docs/plan.md §4.2).
	return cache, os.WriteFile(filepath.Join(cache, "go.mod"), []byte("module main\n\ngo 1.23\n"), 0o644)
}

// Build compiles files to the executable out.
func Build(files []string, out string, stderr io.Writer) error {
	cache, err := Prepare(files)
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	cmd := exec.Command("go", "build", "-o", abs, ".")
	cmd.Dir = cache
	msgs, err := cmd.CombinedOutput()
	if err != nil {
		stderr.Write(cleanErrors(msgs, filepath.Dir(cache)))
		return errors.New("build failed")
	}
	return nil
}

// Run compiles files and runs the program with args. It returns the
// program's exit code.
func Run(files, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	bin := filepath.Join(filepath.Dir(files[0]), ".gim-cache", "gim-run")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if err := Build(files, bin, stderr); err != nil {
		return 1, err
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}

var (
	pkgHeader = regexp.MustCompile(`(?m)^# .*\n`)
	parentRef = regexp.MustCompile(`(?m)^\.\.[/\\]`)
)

// cleanErrors makes go build messages read as Gim messages. Go prints file
// names relative to .gim-cache, so ../main.gim becomes a path relative to the
// current directory (or an absolute path when the sources are outside it).
// The "# package" header lines are dropped.
func cleanErrors(msgs []byte, srcDir string) []byte {
	srcDir, _ = filepath.Abs(srcDir)
	prefix := srcDir + string(filepath.Separator)
	if cwd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(cwd, srcDir); err == nil && !strings.HasPrefix(rel, "..") {
			prefix = filepath.ToSlash(rel) + "/"
			if rel == "." {
				prefix = ""
			}
		}
	}
	msgs = pkgHeader.ReplaceAll(msgs, nil)
	return parentRef.ReplaceAll(msgs, []byte(strings.ReplaceAll(prefix, "$", "$$")))
}
