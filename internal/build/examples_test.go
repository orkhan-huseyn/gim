package build

import (
	"bytes"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// examples maps each examples/<name>.pun to its expected output.
var examples = map[string]string{
	"hello":          "Hello, world!\n",
	"fibonacci":      "0 0 0\n1 1 1\n2 1 1\n3 2 2\n4 3 3\n5 5 5\n6 8 8\n7 13 13\n8 21 21\n9 34 34\n2880067194370816120\n",
	"fizzbuzz":       "1\n2\nFizz\n4\nBuzz\nFizz\n7\n8\nFizz\nBuzz\n11\nFizz\n13\n14\nFizzBuzz\n",
	"primes":         "2\n3\n5\n7\n11\n13\n17\n19\n23\n29\n",
	"collatz":        "1 0\n2 1\n3 7\n4 2\n5 5\n6 8\n7 16\n8 3\n9 19\n10 6\n",
	"errors":         "42 <nil>\nerror: double abc: strconv.Atoi: parsing \"abc\": invalid syntax\nmissing file: true\n",
	"linkedlist":     "size: 5 sum: 15\n5\n4\n3\n2\n1\nreversed:\n1\n2\n3\n4\n5\n",
	"collections":    "[2 3 5 7 11] 5\n[1 2.5]\nann 31\nbob 27\ncy 40\n[9 7] 0\n[1 2] [1 2 3]\n[104 105]\n2 true true\ntrue true true false\n{1 2} true\n[1s 2m0s]\n",
	"shapes":         "rect 1.00\ncircle 3.14\nrect 12.00\n21.5°C\n5\n[1 2]\n",
	"typeswitch":     "nothing\nan integer: 42\na string of length 3\na shape with area 9.0\nan error: oops\na float64\n2 true\nbad number: x\n20\n",
	"targets":        "[1 2] 0\n0 [1 2.5]\n[0.5 0.5 0.5]\n[ann]\n[1 2 3] 3\n",
	"concurrency":    "[1 4 9 16 25]\ncount: 100\nfinished\nstopped\n7 true\n0 false\nclosed channels are always ready: 0\n",
	"enums":          "Red 0 warm\nGreen 1 cool\nBlue 2 cool\nColor(7) unknown\nCreated 201 404\nInfo info\nSaturday true [Monday Tuesday]\n",
	"generics":       "6 4 21.5\n7 pun 2.5\n[A B]\n[false true true]\ny true 1\nanswer=42\n",
	"goenums":        "1 is integer\npun is string\n[1 2] is slice\n2.5 is other\nSunday is a weekend day\nSaturday is a weekend day\n12 months, from January to December\ntrue\n+ 12 true\n* 14 true\n&& 34 true\n",
	"structs":        "Rect(3.0 x 4.0) 12\nRect(6.0 x 8.0) 48\nRect(1.0 x 8.0)\nRect(20.0 x 20.0) Rect(1.0 x 8.0)\n",
	"lambdas":        "[{Bob 25} {Ada 36} {Cy 36}]\ntrue\n[10 20 30]\nIBM\n49\n",
	"comprehensions": "[1 4 9 16 25 36]\n[2 4 6]\nmap[and:3 fun:3 pun:3 too:3]\n[0=go 1=is 2=fun]\n[[1 2 3] [2 4 6] [3 6 9]]\n",
}

// TestExamples runs every example and compares its output.
func TestExamples(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	files, _ := filepath.Glob("../../examples/*.pun")
	if len(files) != len(examples)+1 { // +1: server.pun, see TestServerExample
		t.Errorf("found %d examples, want %d; update the examples map", len(files), len(examples))
	}
	for name, want := range examples {
		t.Run(name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code, err := Run([]string{filepath.Join("../../examples", name+".pun")}, nil, nil, &out, &errOut)
			if err != nil || code != 0 {
				t.Fatalf("code %d, err %v, stderr:\n%s", code, err, errOut.String())
			}
			if out.String() != want {
				t.Errorf("stdout:\n%s\nwant:\n%s", out.String(), want)
			}
		})
	}
}

// TestServerExample starts examples/server.pun and sends it requests.
func TestServerExample(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the Go toolchain")
	}
	bin := filepath.Join(t.TempDir(), "server.exe") // .exe so Windows runs it
	var errOut bytes.Buffer
	if err := Build([]string{"../../examples/server.pun"}, bin, &errOut); err != nil {
		t.Fatalf("build: %v\n%s", err, errOut.String())
	}
	// Find a free port. Another process could take it before the server
	// starts, but that is unlikely in a test.
	l, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	cmd := exec.Command(bin)
	cmd.Env = append(os.Environ(), "PORT="+strconv.Itoa(port))
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()

	base := "http://localhost:" + strconv.Itoa(port)
	get := func(path string) (int, string) {
		resp, err := http.Get(base + path)
		if err != nil {
			return 0, err.Error()
		}
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		return resp.StatusCode, string(body)
	}
	for start := time.Now(); ; time.Sleep(50 * time.Millisecond) {
		if code, _ := get("/hello/x"); code == http.StatusOK {
			break
		}
		if time.Since(start) > 10*time.Second {
			t.Fatal("server did not start")
		}
	}
	for _, c := range []struct{ path, want string }{
		{"/hello/pun", "Hello, pun!\n"},
		{"/count", "hits: 1\n"},
		{"/count", "hits: 2\n"},
		{"/info", `{"name":"pun","routes":["/hello/{name}","/count","/info"]}` + "\n"},
	} {
		if code, body := get(c.path); code != http.StatusOK || body != c.want {
			t.Errorf("GET %s = %d %q, want 200 %q", c.path, code, body, c.want)
		}
	}
}
