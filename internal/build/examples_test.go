package build

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// TestExamples runs examples/*/main.gim and compares stdout with output.txt.
func TestExamples(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	dirs, _ := filepath.Glob("../../examples/*")
	for _, dir := range dirs {
		main := filepath.Join(dir, "main.gim")
		if _, err := os.Stat(main); err != nil {
			continue
		}
		t.Run(filepath.Base(dir), func(t *testing.T) {
			want, err := os.ReadFile(filepath.Join(dir, "output.txt"))
			if err != nil {
				t.Fatal(err)
			}
			var out, errOut bytes.Buffer
			code, err := Run([]string{main}, nil, nil, &out, &errOut)
			if err != nil || code != 0 {
				t.Fatalf("code %d, err %v, stderr:\n%s", code, err, errOut.String())
			}
			if out.String() != string(want) {
				t.Errorf("stdout:\n%s\nwant:\n%s", out.String(), want)
			}
		})
	}
}
