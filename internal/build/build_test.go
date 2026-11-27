package build

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeGim(t *testing.T, name, src string) string {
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
	path := writeGim(t, "hello.gim", "func main():\n    print(\"Hello, world!\")\n")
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
	path := writeGim(t, "exit.gim", "import os\n\nfunc main():\n    os.Exit(3)\n")
	code, err := Run([]string{path}, nil, nil, &bytes.Buffer{}, &bytes.Buffer{})
	if err != nil || code != 3 {
		t.Errorf("Run: code %d, err %v; want code 3", code, err)
	}
}

// TestGoErrorsUseGimLines checks the //line mapping of compiler errors.
func TestGoErrorsUseGimLines(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	path := writeGim(t, "bad.gim", "func main():\n    x := 1\n    print(y)\n")
	var errOut bytes.Buffer
	if _, err := Run([]string{path}, nil, nil, &bytes.Buffer{}, &errOut); err == nil {
		t.Fatal("Run succeeded, want a build error")
	}
	msgs := errOut.String()
	for _, want := range []string{"bad.gim:3: undefined: y", "bad.gim:2: declared and not used: x"} {
		if !strings.Contains(msgs, want) {
			t.Errorf("stderr does not contain %q:\n%s", want, msgs)
		}
	}
	if strings.Contains(msgs, "../") || strings.Contains(msgs, "# ") {
		t.Errorf("stderr has Go paths or headers:\n%s", msgs)
	}
}

func TestPrepareReportsGimPaths(t *testing.T) {
	path := writeGim(t, "bad.gim", "func main():\n    x := [1]\n")
	_, _, err := Prepare([]string{path})
	if err == nil || !strings.HasPrefix(err.Error(), path+":2:10: ") {
		t.Errorf("error = %v, want prefix %s:2:10", err, path)
	}
}

func TestCleanErrors(t *testing.T) {
	cwd, _ := os.Getwd()
	cache := filepath.Join(cwd, "cache")
	sep := string(filepath.Separator)
	msgs := "# command-line-arguments\n.." + sep + "a.gim:3: undefined: y\n" + cwd + sep + "b.gim:4: x\n"
	if got := string(cleanErrors([]byte(msgs), cache, cwd)); got != "a.gim:3: undefined: y\nb.gim:4: x\n" {
		t.Errorf("got %q", got)
	}
}

func TestSourceDirStaysClean(t *testing.T) {
	path := writeGim(t, "hello.gim", "func main():\n    print(1)\n")
	if _, _, err := Prepare([]string{path}); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("source directory has %d entries, want only hello.gim", len(entries))
	}
}
