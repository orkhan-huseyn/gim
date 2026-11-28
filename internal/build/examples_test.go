package build

import (
	"bytes"
	"path/filepath"
	"testing"
)

// examples maps each examples/<name>.gim to its expected output.
var examples = map[string]string{
	"hello":       "Hello, world!\n",
	"fibonacci":   "0 0 0\n1 1 1\n2 1 1\n3 2 2\n4 3 3\n5 5 5\n6 8 8\n7 13 13\n8 21 21\n9 34 34\n2880067194370816120\n",
	"fizzbuzz":    "1\n2\nFizz\n4\nBuzz\nFizz\n7\n8\nFizz\nBuzz\n11\nFizz\n13\n14\nFizzBuzz\n",
	"primes":      "2\n3\n5\n7\n11\n13\n17\n19\n23\n29\n",
	"collatz":     "1 0\n2 1\n3 7\n4 2\n5 5\n6 8\n7 16\n8 3\n9 19\n10 6\n",
	"errors":      "42 <nil>\nerror: strconv.Atoi: parsing \"abc\": invalid syntax\n",
	"linkedlist":  "size: 5 sum: 15\n5\n4\n3\n2\n1\nreversed:\n1\n2\n3\n4\n5\n",
	"collections": "[2 3 5 7 11] 5\n[1 2.5]\nann 31\nbob 27\ncy 40\n[9 7] 0\n[1 2] [1 2 3]\n[104 105]\n{1 2} true\n[1s 2m0s]\n",
	"shapes":      "rect 1.00\ncircle 3.14\nrect 12.00\n21.5°C\n5\n[1 2]\n",
	"structs":     "Rect(3.0 x 4.0) 12\nRect(6.0 x 8.0) 48\nRect(1.0 x 8.0)\nRect(20.0 x 20.0) Rect(1.0 x 8.0)\n",
}

// TestExamples runs every example and compares its output.
func TestExamples(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	files, _ := filepath.Glob("../../examples/*.gim")
	if len(files) != len(examples) {
		t.Errorf("found %d examples, want %d; update the examples map", len(files), len(examples))
	}
	for name, want := range examples {
		t.Run(name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code, err := Run([]string{filepath.Join("../../examples", name+".gim")}, nil, nil, &out, &errOut)
			if err != nil || code != 0 {
				t.Fatalf("code %d, err %v, stderr:\n%s", code, err, errOut.String())
			}
			if out.String() != want {
				t.Errorf("stdout:\n%s\nwant:\n%s", out.String(), want)
			}
		})
	}
}
