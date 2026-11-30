package build

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePun(t *testing.T, name, src string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRunHelloWorld(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	path := writePun(t, "hello.pun", "func main():\n    print(\"Hello, world!\")\n")
	var out, errOut bytes.Buffer
	code, err := Run([]string{path}, nil, nil, &out, &errOut)
	if err != nil || code != 0 {
		t.Fatalf("Run: code %d, err %v, stderr:\n%s", code, err, errOut.String())
	}
	if out.String() != "Hello, world!\n" {
		t.Errorf("stdout = %q", out.String())
	}
}

func TestRunExitCode(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	path := writePun(t, "exit.pun", "import os\n\nfunc main():\n    os.Exit(3)\n")
	code, err := Run([]string{path}, nil, nil, &bytes.Buffer{}, &bytes.Buffer{})
	if err != nil || code != 3 {
		t.Errorf("Run: code %d, err %v; want code 3", code, err)
	}
}

// TestGoErrorsUsePunLines checks the //line mapping of compiler errors.
func TestGoErrorsUsePunLines(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	path := writePun(t, "bad.pun", "import os\n\nfunc main():\n    x := 1\n    print(y)\n")
	var errOut bytes.Buffer
	if _, err := Run([]string{path}, nil, nil, &bytes.Buffer{}, &errOut); err == nil {
		t.Fatal("Run succeeded, want a build error")
	}
	msgs := errOut.String()
	for _, want := range []string{"bad.pun:5: undefined: y", "bad.pun:4: declared and not used: x", "bad.pun:1: \"os\" imported and not used"} {
		if !strings.Contains(msgs, want) {
			t.Errorf("stderr does not contain %q:\n%s", want, msgs)
		}
	}
	if strings.Contains(msgs, "../") || strings.Contains(msgs, "# ") {
		t.Errorf("stderr has Go paths or headers:\n%s", msgs)
	}
}

func TestPrepareReportsPunPaths(t *testing.T) {
	path := writePun(t, "bad.pun", "func main():\n    x := []\n")
	_, _, err := Prepare([]string{path})
	if err == nil || !strings.HasPrefix(err.Error(), path+":2:10: ") {
		t.Errorf("error = %v, want prefix %s:2:10", err, path)
	}
}

func TestCleanErrors(t *testing.T) {
	cwd, _ := os.Getwd()
	cache := filepath.Join(cwd, "cache")
	sep := string(filepath.Separator)
	msgs := "# command-line-arguments\n.." + sep + "a.pun:3: undefined: y\n" + cwd + sep + "b.pun:4: x\n"
	if got := string(cleanErrors([]byte(msgs), cache, cwd)); got != "a.pun:3: undefined: y\nb.pun:4: x\n" {
		t.Errorf("got %q", got)
	}
}

func TestSourceDirStaysClean(t *testing.T) {
	path := writePun(t, "hello.pun", "func main():\n    print(1)\n")
	if _, _, err := Prepare([]string{path}); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("source directory has %d entries, want only hello.pun", len(entries))
	}
}

// TestModule builds a module with two Pun packages, a Go file in a Pun
// package and a plain Go package.
func TestModule(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	before, _ := os.ReadFile("testdata/app/pun.mod")
	var out, errOut bytes.Buffer
	code, err := Run([]string{"testdata/app/main.pun"}, nil, nil, &out, &errOut)
	if err != nil || code != 0 {
		t.Fatalf("code %d, err %v, stderr:\n%s", code, err, errOut.String())
	}
	if want := "pun Book 369\ngo Tool 304\n1 42\n"; out.String() != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", out.String(), want)
	}
	if after, _ := os.ReadFile("testdata/app/pun.mod"); !bytes.Equal(before, after) {
		t.Errorf("pun.mod changed:\n%s", after)
	}
	if _, err := os.Stat("testdata/app/pun.sum"); err == nil {
		t.Error("pun.sum was written for a module without requirements")
	}
}

func TestModuleImportCycle(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"pun.mod":  "module m\n",
		"a/a.pun":  "import \"m/b\" as b\n\nfunc A():\n    b.B()\n",
		"b/b.pun":  "import \"m/a\" as a\n\nfunc B():\n    a.A()\n",
		"main.pun": "import \"m/a\" as a\n\nfunc main():\n    a.A()\n",
	} {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(src), 0o644)
	}
	err := Build([]string{filepath.Join(dir, "main.pun")}, filepath.Join(dir, "out"), io.Discard)
	if err == nil || !strings.Contains(err.Error(), "m/a -> m/b -> m/a") {
		t.Errorf("error = %v, want an import cycle", err)
	}
}

// TestTestModule runs pun test on every package of the test module: a
// _test.pun file in a Pun package and a _test.go file in a Go package.
func TestTestModule(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	var out bytes.Buffer
	code, err := Test("testdata/app/...", nil, &out)
	if err != nil || code != 0 {
		t.Fatalf("code %d, err %v, output:\n%s", code, err, out.String())
	}
	for _, want := range []string{"ok  \texample.com/app/store", "ok  \texample.com/app/util"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output does not contain %q:\n%s", want, out.String())
		}
	}
}

// TestTestFailure checks that a failing test reports its .pun line.
func TestTestFailure(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "calc.pun"), []byte("func Add(a: int, b: int) -> int:\n    return a - b\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "calc_test.pun"), []byte("import testing\n\nfunc TestAdd(t: ref testing.T):\n    if Add(2, 2) != 4:\n        t.Errorf(\"Add(2, 2) = %d\", Add(2, 2))\n"), 0o644)
	var out bytes.Buffer
	code, err := Test(dir, nil, &out)
	if err != nil || code != 1 {
		t.Fatalf("code %d, err %v, want code 1", code, err)
	}
	if !strings.Contains(out.String(), "calc_test.pun:5: Add(2, 2) = 0") {
		t.Errorf("output does not show the .pun line:\n%s", out.String())
	}
}

// TestGoTypesInPunPackage checks that a .pun file sees the types of a .go
// file in its package when lowering needs them: a slice literal of a Go
// struct and a positional struct literal.
func TestGoTypesInPunPackage(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	dir := t.TempDir()
	for name, src := range map[string]string{
		"pun.mod":          "module m\n",
		"lib/log.go":       "package lib\n\ntype Log struct{ Index int }\n",
		"lib/store.pun":    "func count(logs: slice[ref Log]) -> int:\n    return len(logs)\n\nfunc One() -> int:\n    l := ref Log(7)\n    return count([l]) + l.Index\n",
		"lib/lib_test.pun": "import testing\n\nfunc TestOne(t: ref testing.T):\n    if One() != 8:\n        t.Errorf(\"One() = %d\", One())\n",
	} {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(src), 0o644)
	}
	var out bytes.Buffer
	code, err := Test(filepath.Join(dir, "lib"), nil, &out)
	if err != nil || code != 0 {
		t.Fatalf("code %d, err %v, output:\n%s", code, err, out.String())
	}
}
