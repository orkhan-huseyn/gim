package lower

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/parser"
)

var update = flag.Bool("update", false, "rewrite the .go.golden files")

func lowerSrc(name string, src []byte) (string, error) {
	f, err := parser.ParseFile(name, src)
	if err != nil {
		return "", err
	}
	out, err := Package([]*ast.File{f}, []string{name}, Config{})
	if err != nil {
		return "", err
	}
	return string(out[0]), nil
}

// TestGolden lowers testdata/*.pun and compares with the .go.golden files.
// Run go test ./internal/lower -update to rewrite them.
func TestGolden(t *testing.T) {
	files, _ := filepath.Glob("testdata/*.pun")
	if len(files) == 0 {
		t.Fatal("no testdata")
	}
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := lowerSrc(filepath.Base(path), src)
		if err != nil {
			t.Errorf("%s: %v", path, err)
			continue
		}
		golden := strings.TrimSuffix(path, ".pun") + ".go.golden"
		if *update {
			os.WriteFile(golden, []byte(got), 0o644)
			continue
		}
		want, err := os.ReadFile(golden)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Errorf("%s: output differs from %s\n%s", path, golden, got)
		}
	}
}

func TestExprs(t *testing.T) {
	cases := []struct{ src, want string }{
		{"a + b * c", "a + (b * c)"},
		{"(a + b) * c", "(a + b) * c"},
		{"a and not b or c", "(a && (!b)) || c"},
		{"p is nil", "p == nil"},
		{"p is not nil", "p != nil"},
		{"true", "true"},
		{"-x.y", "-x.y"},
		{"(a + b).c", "(a + b).c"},
		{"xs[1:3, cap=4]", "xs[1:3:4]"},
		{"xs[:]", "xs[:]"},
		{"f(*xs)", "f(xs...)"},
		{"m[K, V]", "m[K, V]"},
		{"ref x", "&x"},
		{`f"{x} is {y:.2f}%"`, `fmt.Sprintf("%v is %.2f%%", x, y)`},
		{`f"100%\n"`, `"100%\n"`},
		{`e"no such user"`, `errors.New("no such user")`},
		{"sleep(2)", "time.Sleep(2 * time.Second)"},
		{"sleep(0.5)", "time.Sleep(time.Duration(0.5 * float64(time.Second)))"},
		{"sleep(n)", "time.Sleep(time.Duration(float64(n) * float64(time.Second)))"},
		{"deref p.Next", "*p.Next"},
		{"deref (p + 1)", "*(p + 1)"},
		{"ref Node(Value=1, Next=n)", "&Node{Value: 1, Next: n}"},
		{"pkg.T(A=1)", "pkg.T{A: 1}"},
		{"Point(1, 2)", "Point(1, 2)"},
		{`"it's \"q\""`, `"it's \"q\""`},
		{`'a'`, `'a'`},
		{`'\n'`, `'\n'`},
		{"char(65)", "rune(65)"},
		{"`\\d+`", `"\\d+"`},
		{"`a\\d\nb`", `"a\\d\nb"`},
		{`"\x41é\t"`, `"Aé\t"`},
		{"[1, 2]", "[]int{1, 2}"},
		{"x as int + 1", "x.(int) + 1"},
		{"str(b)", "string(b)"},
		{"make(dict[str, slice[int]], 4)", "make(map[string][]int, 4)"},
		{"make(Channel[int], 1)", "make(chan int, 1)"},
		{"make(Channel[Empty])", "make(chan struct{})"},
		{"dict[str, Empty]()", "map[string]struct{}{}"},
		{"Empty()", "struct{}{}"},
		{"[Empty()]", "[]struct{}{struct{}{}}"},
		{"ReceiveChannel[int](ch)", "(<-chan int)(ch)"},
		{"<-ch + 1", "(<-ch) + 1"},
		{"Max[float64](1, 2)", "Max[float64](1, 2)"},
		{"Pair[str, int](Key=k)", "Pair[string, int]{Key: k}"},
		{"deref p as T", "(*p).(T)"},
		{"[1, 2.5]", "[]float64{1, 2.5}"},
		{`{"a": [1]}`, `map[string][]int{"a": []int{1}}`},
		{"slice[float64]([1, 2])", "[]float64{1, 2}"},
		{"slice[slice[int]]([[1], []])", "[][]int{{1}, {}}"},
		{`slice[any]([1, [2], {"a": 3}])`, `[]any{1, []int{2}, map[string]int{"a": 3}}`},
		{"dict[str, array[int, 2]]({\"a\": [1, 2]})", `map[string][2]int{"a": {1, 2}}`},
		{"dict[str, int]()", "map[string]int{}"},
		{`slice[byte]("hi")`, `[]byte("hi")`},
		{"array[int, 2]([1, 2])", "[2]int{1, 2}"},
	}
	for _, c := range cases {
		got, err := lowerSrc("t.pun", []byte("func f():\n    x := "+c.src+"\n"))
		if err != nil {
			t.Errorf("%q: %v", c.src, err)
			continue
		}
		line := got[strings.Index(got, "x := ")+5:]
		if line = line[:strings.Index(line, "\n")]; line != c.want {
			t.Errorf("%q: got %s, want %s", c.src, line, c.want)
		}
	}
}

func TestErrors(t *testing.T) {
	cases := []struct{ src, want string }{
		{"func f():\n    x := []\n", "t.pun:2:10: an empty slice needs a type"},
		{"func f(n: int):\n    for i in range(0, 9, n):\n        pass\n", "t.pun:2:26: the step of range must be an integer constant, such as 2 or -1"},
		{"func f():\n    for i in range(0, 9, 0):\n        pass\n", "t.pun:2:26: the step of range cannot be 0"},
		{"func f():\n    x := [1, \"a\"]\n", "t.pun:2: cannot find the element type of this literal"},
		{"func f():\n    x := {}\n", "t.pun:2:10: an empty dict needs a type"},
		{"func f(x: any):\n    f([])\n", "t.pun:2: an empty slice needs a type"},
		{"func f() -> any:\n    return {}\n", "t.pun:2: an empty dict needs a type"},
		{"func f():\n    a := array(1)\n", "t.pun:2:15: array takes a slice literal with elements"},
		{"func f():\n    a := array([])\n", "t.pun:2:15: array takes a slice literal with elements"},
		{"func f():\n    x := y as? int\n", "t.pun:2:12: as? needs two targets"},
		{"enum E:\n    A\n    A\n", "t.pun:3:5: A is declared twice in enum E"},
		{"enum E:\n    values\n", "t.pun:2:5: an enum member cannot be named values"},
		{"enum E(str):\n    A = \"a\"\n    B\n", "t.pun:3:5: B needs a value"},
		{"enum E:\n    A\nfunc f():\n    x := E.B\n", "t.pun:4:12: enum E has no member B"},
		{"import time\nfunc f():\n    x := time.Weekday.Funday\n", "t.pun:3:23: time.Weekday has no member Funday"},
		{"func f():\n    go x\n", "t.pun:2:8: go needs a function call or a func block"},
		{"func f():\n    select:\n        case x := 1:\n            pass\n", "t.pun:3:14: a select case must send"},
		{"func f():\n    c := Channel[int]()\n", "t.pun:2:22: make a channel with make(Channel[T], size)"},
		{"func f():\n    x := Empty(1)\n", "t.pun:2:15: Empty() takes no arguments"},
		{"func f(n: int):\n    x := 1 in n\n", "t.pun:2: in works on a set, dict, slice, array or str"},
		{"func f(s: str):\n    x := 1 in s\n", "t.pun:2: in on a str needs a str or char on the left"},
		{"func f():\n    for a, b in xs:\n        pass\n", "t.pun:2:5: a for loop over a slice or dict has one target"},
		{"func f():\n    for x in 5:\n        pass\n", "t.pun:2: cannot iterate over int; use range(n)"},
		{"func f():\n    p := P(1, X=1)\n", "t.pun:2:12: a struct literal cannot mix keyword and positional arguments"},
		{"struct P:\n    X: int\nfunc f():\n    p := P(*a)\n", "t.pun:4:12: a struct literal cannot have a *spread argument"},
		{"func f():\n    f(*a, b)\n", "t.pun:2:7: a *spread argument must be the last argument"},
		{"func f():\n    xs := [y for y in nothing]\n", "t.pun:2: cannot find the element type of this comprehension"},
		{"func f():\n    g := x -> x * 2\n", "t.pun:2: cannot find the types of this lambda; write them"},
		{"import strings\nfunc f():\n    strings.Map((a, b) -> a, \"x\")\n", "t.pun:3: cannot find the types of this lambda"},
		{"func f():\n    sleep()\n", "t.pun:2:10: sleep takes one argument: the number of seconds"},
		{"from a import B\n", "t.pun:1:1: from-imports are not supported yet"},
		{"import os\nfunc f():\n    os.Remove(\"x\")?\n", "t.pun:3:19: ? needs a function whose last result is error; add error to the results, or use if f() fails:"},
		{"func f() -> error:\n    x := len(g()?)\n", "t.pun:2:17: ? is valid only on the outer call of a statement"},
		{"func f() -> error:\n    return g()?\n", "t.pun:2:15: ? is valid only on the outer call of a statement"},
		{"func f() -> error:\n    x += g()?\n", "t.pun:2:13: ? is valid only on the outer call of a statement"},
		{"func f(g: func() -> error):\n    h := () ->\n        g()?\n", "t.pun:3:12: ? in a lambda is not supported yet"},
		{"import os\nfunc f():\n    if os.ReadFile(\"x\") fails:\n        pass\n", "t.pun:3: fails needs a call that returns only an error"},
		{"func f(x: slice[int, int]):\n    pass\n", "t.pun:1:16: wrong number of type arguments; write slice[T]"},
		{"struct S[T]:\n    X: T\nfunc (s: S[T]) M[U]():\n    pass\n", "t.pun:3:18: a method cannot have type parameters"},
		{"func f(a: int, b: int) -> int:\n    return -(a < b)\n", "t.pun:2: cannot negate bool (a < b)\n    hint: run with --farhad"},
	}
	for _, c := range cases {
		_, err := lowerSrc("t.pun", []byte(c.src))
		if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("%q: error = %v, want prefix %q", c.src, err, c.want)
		}
	}
}

// TestFarhad checks that Farhad mode lowers -b on a bool b to the -1/0 mask.
func TestFarhad(t *testing.T) {
	f, err := parser.ParseFile("t.pun", []byte("func f(a: int, b: int) -> int:\n    return a ^ ((a ^ b) & -(a < b))\n"))
	if err != nil {
		t.Fatal(err)
	}
	out, err := Package([]*ast.File{f}, []string{"t.pun"}, Config{Farhad: true})
	if err != nil {
		t.Fatal(err)
	}
	if want := "func() int {\n\t\tif a < b {\n\t\t\treturn -1\n\t\t}\n\t\treturn 0\n\t}()"; !strings.Contains(string(out[0]), want) {
		t.Errorf("got\n%s\nwant it to contain\n%s", out[0], want)
	}
}
