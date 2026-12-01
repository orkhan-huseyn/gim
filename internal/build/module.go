package build

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"go/build"
	"go/importer"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/lexer"
	"github.com/orkhan-huseyn/pun/internal/lower"
	"github.com/orkhan-huseyn/pun/internal/parser"
)

// A module is a directory tree with a pun.mod file at its root. pun.mod has
// the syntax of go.mod. Each directory with .pun files is a package. The
// build mirrors the module in the cache directory, with pun.mod as go.mod,
// and runs the Go toolchain there.
type module struct {
	root  string // absolute directory of pun.mod
	path  string // module path
	cache string
}

// findModule returns the module that holds dir, or nil if no parent
// directory has a pun.mod.
func findModule(dir string) (*module, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for d := abs; ; d = filepath.Dir(d) {
		data, err := os.ReadFile(filepath.Join(d, "pun.mod"))
		if err == nil {
			m := &module{root: d}
			if m.path = modulePath(data); m.path == "" {
				return nil, fmt.Errorf("%s: no module line", filepath.Join(d, "pun.mod"))
			}
			if m.cache, err = cacheDir(d); err != nil {
				return nil, err
			}
			return m, nil
		}
		if filepath.Dir(d) == d {
			return nil, nil
		}
	}
}

func modulePath(punMod []byte) string {
	sc := bufio.NewScanner(bytes.NewReader(punMod))
	for sc.Scan() {
		if f := strings.Fields(sc.Text()); len(f) == 2 && f[0] == "module" {
			return strings.Trim(f[1], `"`)
		}
	}
	return ""
}

// pkg is a Pun package of the module.
type pkg struct {
	rel   string // directory relative to the module root, "." for the root
	files []string
	trees []*ast.File
}

func (m *module) importPath(p *pkg) string {
	if p.rel == "." {
		return m.path
	}
	return m.path + "/" + filepath.ToSlash(p.rel)
}

// name is the package name: main if a file declares func main, else the
// directory name.
func (m *module) name(p *pkg) string {
	for _, t := range p.trees {
		for _, d := range t.Decls {
			if f, ok := d.(*ast.FuncDecl); ok && f.Recv == nil && f.Name.Name == "main" {
				return "main"
			}
		}
	}
	return strings.NewReplacer("-", "_", ".", "_").Replace(path.Base(m.importPath(p)))
}

// goFiles lists the .go files of p that the default build context builds.
func (m *module) goFiles(p *pkg) ([]string, error) {
	dir := filepath.Join(m.root, p.rel)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		if ok, err := build.Default.MatchFile(dir, e.Name()); err == nil && ok {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files, nil
}

// packages parses the Pun packages of the module. Directories whose names
// start with "." or "_", and testdata directories, are skipped, as in Go.
func (m *module) packages() ([]*pkg, error) {
	byDir := map[string]*pkg{}
	err := filepath.WalkDir(m.root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if p != m.root && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".pun") {
			return nil
		}
		rel, _ := filepath.Rel(m.root, filepath.Dir(p))
		if byDir[rel] == nil {
			byDir[rel] = &pkg{rel: rel}
		}
		byDir[rel].files = append(byDir[rel].files, p)
		return nil
	})
	if err != nil {
		return nil, err
	}
	var pkgs []*pkg
	for _, p := range byDir {
		for _, f := range p.files {
			src, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			t, err := parser.ParseFile(f, src)
			if err != nil {
				return nil, err
			}
			p.trees = append(p.trees, t)
		}
		pkgs = append(pkgs, p)
	}
	sort.Slice(pkgs, func(i, j int) bool { return pkgs[i].rel < pkgs[j].rel })
	return m.order(pkgs)
}

// order sorts pkgs so that each package comes after the module packages it
// imports. The type check of a package needs them lowered first.
func (m *module) order(pkgs []*pkg) ([]*pkg, error) {
	byPath := map[string]*pkg{}
	for _, p := range pkgs {
		byPath[m.importPath(p)] = p
	}
	const (
		visiting = 1
		done     = 2
	)
	state := map[*pkg]int{}
	var out []*pkg
	var visit func(p *pkg, chain []string) error
	visit = func(p *pkg, chain []string) error {
		switch state[p] {
		case done:
			return nil
		case visiting:
			return fmt.Errorf("import cycle: %s", strings.Join(append(chain, m.importPath(p)), " -> "))
		}
		state[p] = visiting
		for _, t := range p.trees {
			for _, im := range t.Imports {
				if dep := byPath[im.Path]; dep != nil {
					if err := visit(dep, append(chain, m.importPath(p))); err != nil {
						return err
					}
				}
			}
		}
		state[p] = done
		out = append(out, p)
		return nil
	}
	for _, p := range pkgs {
		if err := visit(p, nil); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// prepare writes the module to the cache directory: go.mod and go.sum from
// pun.mod and pun.sum, every .go file as it is, and the lowered Pun packages.
func (m *module) prepare() error {
	if err := os.RemoveAll(m.cache); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(m.root, "pun.mod"), filepath.Join(m.cache, "go.mod")); err != nil {
		return err
	}
	if err := copyFile(filepath.Join(m.root, "pun.sum"), filepath.Join(m.cache, "go.sum")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	// .go files are copied first, so Pun packages can import Go packages of
	// the module, and a .go file in a Pun package is part of that package.
	err := filepath.WalkDir(m.root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
			return err
		}
		rel, _ := filepath.Rel(m.root, p)
		if strings.HasPrefix(rel, ".") || strings.Contains(rel, string(filepath.Separator)+".") {
			return nil
		}
		return copyFile(p, filepath.Join(m.cache, rel))
	})
	if err != nil {
		return err
	}
	pkgs, err := m.packages()
	if err != nil {
		return err
	}
	// The source importer reads build.Default, and go/build finds the main
	// module from its Dir.
	defer func(dir string) { build.Default.Dir = dir }(build.Default.Dir)
	build.Default.Dir = m.cache
	imp := &moduleImporter{
		std:  importer.Default(),
		src:  importer.ForCompiler(token.NewFileSet(), "source", nil).(types.ImporterFrom),
		dir:  m.cache,
		path: m.path,
	}
	for _, p := range pkgs {
		goFiles, err := m.goFiles(p)
		if err != nil {
			return err
		}
		cfg := lower.Config{Name: m.name(p), Path: m.importPath(p), Importer: imp, GoFiles: goFiles, Farhad: Farhad}
		srcs, err := lower.Package(p.trees, p.files, cfg)
		if err != nil {
			return relError(err)
		}
		for i, f := range p.files {
			out := filepath.Join(m.cache, p.rel, strings.TrimSuffix(filepath.Base(f), ".pun")+".go")
			if _, err := os.Stat(out); err == nil {
				return fmt.Errorf("%s: a .go file of the same name exists", f)
			}
			if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
				return err
			}
			if err := os.WriteFile(out, srcs[i], 0o644); err != nil {
				return err
			}
		}
	}
	return nil
}

// pattern returns the package pattern of dir for the go command: ./store,
// or ./store/... with all packages below it if recursive.
func (m *module) pattern(dir string, recursive bool) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(m.root, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("%s is not in the module at %s", dir, m.root)
	}
	p := "./" + filepath.ToSlash(rel)
	if recursive {
		p = strings.TrimSuffix(p, "/.") + "/..."
	}
	return p, nil
}

// goCmd runs go with args, then the package pattern and then more, in the
// cache directory, and returns its output. Afterwards pun.mod and pun.sum
// get the changes that go made to go.mod and go.sum, such as new
// requirements and checksums.
func (m *module) goCmd(args []string, pattern string, more ...string) ([]byte, error) {
	args = append(append(append([]string{}, args...), "-mod=mod", pattern), more...)
	cmd := exec.Command("go", args...)
	cmd.Dir = m.cache
	msgs, runErr := cmd.CombinedOutput()
	for _, f := range [][2]string{{"go.mod", "pun.mod"}, {"go.sum", "pun.sum"}} {
		if err := syncBack(filepath.Join(m.cache, f[0]), filepath.Join(m.root, f[1])); err != nil {
			return msgs, err
		}
	}
	return cleanErrors(msgs, m.cache, m.root), runErr
}

// syncBack copies the generated file to the source file if they differ.
func syncBack(generated, source string) error {
	data, err := os.ReadFile(generated)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if old, err := os.ReadFile(source); err == nil && bytes.Equal(old, data) {
		return nil
	}
	return os.WriteFile(source, data, 0o644)
}

func copyFile(from, to string) error {
	data, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	return os.WriteFile(to, data, 0o644)
}

// relError writes the file of a Pun error relative to the current directory.
func relError(err error) error {
	var e *lexer.Error
	if errors.As(err, &e) {
		if cwd, cerr := os.Getwd(); cerr == nil {
			if rel, rerr := filepath.Rel(cwd, e.File); rerr == nil && !strings.HasPrefix(rel, "..") {
				e.File = rel
			}
		}
	}
	return err
}

// moduleImporter finds the packages that a package of the module imports:
// standard library packages from export data, all others (the module's own
// packages, lowered before, and its requirements) from source in the cache.
type moduleImporter struct {
	std  types.Importer
	src  types.ImporterFrom
	dir  string // the cache directory; go list runs there
	path string // module path
}

func (i *moduleImporter) Import(path string) (*types.Package, error) {
	return i.ImportFrom(path, i.dir, 0)
}

func (i *moduleImporter) ImportFrom(p, _ string, mode types.ImportMode) (*types.Package, error) {
	local := p == i.path || strings.HasPrefix(p, i.path+"/")
	if first, _, _ := strings.Cut(p, "/"); !local && !strings.Contains(first, ".") {
		return i.std.Import(p)
	}
	return i.src.ImportFrom(p, i.dir, mode)
}
