// Package build compiles Pun files to Go and runs the Go toolchain on them.
// Generated files live in the user cache directory, so the source directory
// stays clean. Files in a directory tree with a pun.mod are built as a module
// (module.go); other files are built alone and can import only the standard
// library.
package build

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/lexer"
	"github.com/orkhan-huseyn/pun/internal/lower"
	"github.com/orkhan-huseyn/pun/internal/parser"
)

// cacheDir returns the directory for the generated Go files of the Pun
// files in dir: <user cache>/pun/<hash of dir>.
func cacheDir(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	base, err := os.UserCacheDir()
	if err != nil {
		base = os.TempDir()
	}
	sum := sha256.Sum256([]byte(abs))
	return filepath.Join(base, "pun", hex.EncodeToString(sum[:8])), nil
}

// Farhad turns on Farhad mode for every package that is built: -b on a
// bool b is -1 if b is true, else 0.
var Farhad bool

// Prepare lowers files into their cache directory and returns it with the
// generated .go files. All files must be in one directory.
func Prepare(files []string) (cache string, goFiles []string, err error) {
	if len(files) == 0 {
		return "", nil, errors.New("no .pun files")
	}
	dir := filepath.Dir(files[0])
	if cache, err = cacheDir(dir); err != nil {
		return "", nil, err
	}
	if err := os.MkdirAll(cache, 0o755); err != nil {
		return "", nil, err
	}
	stale, _ := filepath.Glob(filepath.Join(cache, "*.go"))
	for _, f := range stale {
		os.Remove(f)
	}
	trees := make([]*ast.File, len(files))
	for i, f := range files {
		if filepath.Dir(f) != dir {
			return "", nil, fmt.Errorf("%s: all files must be in one directory", f)
		}
		src, err := os.ReadFile(f)
		if err != nil {
			return "", nil, err
		}
		if trees[i], err = parser.ParseFile(f, src); err != nil {
			return "", nil, err
		}
	}
	abs := make([]string, len(files))
	for i, f := range files {
		if abs[i], err = filepath.Abs(f); err != nil {
			return "", nil, err
		}
	}
	goSrcs, err := lower.Package(trees, abs, lower.Config{Farhad: Farhad})
	var lexErr *lexer.Error
	if errors.As(err, &lexErr) {
		for i := range abs {
			if lexErr.File == abs[i] {
				lexErr.File = files[i] // report the path as the user wrote it
			}
		}
	}
	if err != nil {
		return "", nil, err
	}
	for i, f := range files {
		name := strings.TrimSuffix(filepath.Base(f), ".pun") + ".go"
		if err := os.WriteFile(filepath.Join(cache, name), goSrcs[i], 0o644); err != nil {
			return "", nil, err
		}
		goFiles = append(goFiles, name)
	}
	return cache, goFiles, nil
}

// Build compiles files to the executable out. In a module, it builds the
// package of the directory of files.
func Build(files []string, out string, stderr io.Writer) error {
	if len(files) == 0 {
		return errors.New("no .pun files")
	}
	abs, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	m, err := findModule(filepath.Dir(files[0]))
	if err != nil {
		return err
	}
	if m != nil {
		if err := m.prepare(); err != nil {
			return err
		}
		pattern, err := m.pattern(filepath.Dir(files[0]), false)
		if err != nil {
			return err
		}
		if msgs, err := m.goCmd([]string{"build", "-o", abs}, pattern); err != nil {
			stderr.Write(msgs)
			return errors.New("build failed")
		}
		return nil
	}
	cache, goFiles, err := Prepare(files)
	if err != nil {
		return err
	}
	// The files are named on the command line, so Go builds them as one
	// package without a go.mod.
	cmd := exec.Command("go", append([]string{"build", "-o", abs}, goFiles...)...)
	cmd.Dir = cache
	msgs, err := cmd.CombinedOutput()
	if err != nil {
		stderr.Write(cleanErrors(msgs, cache, filepath.Dir(files[0])))
		return errors.New("build failed")
	}
	return nil
}

// Run compiles files and runs the program with args. It returns the
// program's exit code.
func Run(files, args []string, stdin io.Reader, stdout, stderr io.Writer) (int, error) {
	if len(files) == 0 {
		return 1, errors.New("no .pun files")
	}
	cache, err := cacheDir(filepath.Dir(files[0]))
	if err != nil {
		return 1, err
	}
	bin := filepath.Join(cache+"-bin", "pun-run")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		return 1, err
	}
	if err := Build(files, bin, stderr); err != nil {
		return 1, err
	}
	cmd := exec.Command(bin, args...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	err = cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}

// Test runs go test on the package in dir, with flags after the package.
// In a module, "dir/..." tests every package below dir. Test files are
// _test.pun and _test.go files; a _test.pun file is in the package it tests.
// The output of go test goes to stdout. Test returns its exit code.
func Test(dir string, flags []string, stdout io.Writer) (int, error) {
	recursive := strings.HasSuffix(filepath.ToSlash(dir), "/...") || dir == "..."
	if recursive {
		dir = strings.TrimSuffix(strings.TrimSuffix(filepath.ToSlash(dir), "..."), "/")
		if dir == "" {
			dir = "."
		}
	}
	m, err := findModule(dir)
	if err != nil {
		return 1, err
	}
	var msgs []byte
	if m != nil {
		if err := m.prepare(); err != nil {
			return 1, err
		}
		pattern, err := m.pattern(dir, recursive)
		if err != nil {
			return 1, err
		}
		msgs, err = m.goCmd([]string{"test"}, pattern, flags...)
		stdout.Write(msgs)
		return exitCode(err)
	}
	if recursive {
		return 1, errors.New("dir/... needs a module: add a pun.mod")
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.pun"))
	cache, goFiles, err := Prepare(files)
	if err != nil {
		return 1, err
	}
	cmd := exec.Command("go", append(append([]string{"test"}, goFiles...), flags...)...)
	cmd.Dir = cache
	msgs, err = cmd.CombinedOutput()
	stdout.Write(cleanErrors(msgs, cache, dir))
	return exitCode(err)
}

// exitCode returns the exit code of a finished command and err if it did
// not run.
func exitCode(err error) (int, error) {
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), nil
	}
	if err != nil {
		return 1, err
	}
	return 0, nil
}

var pkgHeader = regexp.MustCompile(`(?m)^# .*\n`)

// cleanErrors makes go build messages read as Pun messages. Go names a file
// relative to the cache directory or by its absolute path, whichever is
// shorter. Both forms become a path relative to the current directory (or
// stay absolute when srcDir is outside it). "# package" lines are dropped.
func cleanErrors(msgs []byte, cache, srcDir string) []byte {
	srcDir, _ = filepath.Abs(srcDir)
	sep := string(filepath.Separator)
	prefix := srcDir + sep
	if cwd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(cwd, srcDir); err == nil && !strings.HasPrefix(rel, "..") {
			prefix = rel + sep
			if rel == "." {
				prefix = ""
			}
		}
	}
	forms := []string{srcDir + sep}
	if rel, err := filepath.Rel(cache, srcDir); err == nil {
		forms = append(forms, rel+sep)
	}
	lines := strings.SplitAfter(string(pkgHeader.ReplaceAll(msgs, nil)), "\n")
	for i, line := range lines {
		for _, form := range forms {
			if strings.HasPrefix(line, form) {
				lines[i] = prefix + line[len(form):]
				break
			}
		}
	}
	return []byte(strings.Join(lines, ""))
}
