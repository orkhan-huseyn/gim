package parser

import (
	"strings"
	"testing"

	"github.com/orkhan-huseyn/pun/internal/ast"
)

// parseBody parses src as the body of a function and formats its statements.
func parseBody(src string) (string, error) {
	lines := strings.Split(src, "\n")
	for i := range lines {
		lines[i] = "    " + lines[i]
	}
	f, err := ParseFile("t.pun", []byte("func f():\n"+strings.Join(lines, "\n")+"\n"))
	if err != nil {
		return "", err
	}
	var parts []string
	for _, s := range f.Decls[0].(*ast.FuncDecl).Body {
		parts = append(parts, ast.Sexp(s))
	}
	return strings.Join(parts, " "), nil
}

func TestStmt(t *testing.T) {
	cases := []struct{ src, want string }{
		// simple statements
		{"x := 1", "(:= x 1)"},
		{"a, b = b, a", "(= (a b) (b a))"},
		{"x += 1", "(+= x 1)"},
		{"x /= 2", "(/= x 2)"},
		{"xs[0] = 1", "(= (index xs 0) 1)"},
		{"p.X = 1", "(= (. p X) 1)"},
		{"n, err := f()", "(:= (n err) (call f))"},
		{"f(x)", "(call f x)"},
		{"return", "(return)"},
		{"return a, b", "(return a b)"},
		{"pass", "pass"},
		{"var x: int", "(var x int _)"},
		{"var x = 1", "(var x _ 1)"},
		{"var a, b: int", "(var (a b) int _)"},
		{"var m: dict[str, int] = {}", "(var m (index dict str int) (dict))"},
		{"const N = 10", "(const N _ 10)"},
		{"const N: int64 = 10", "(const N int64 10)"},
		{"a\nb", "a b"},

		// compound statements
		{"if a:\n    b\nelif c:\n    d\nelse:\n    e",
			"(if a (block b) (block (if c (block d) (block e))))"},
		{"if (v := f()) > 0:\n    g(v)", "(if (> (:= v (call f)) 0) (block (call g v)))"},
		{"while i < n:\n    i += 1", "(while (< i n) (block (+= i 1)))"},
		{"while true:\n    break", "(while true (block (break)))"},
		{"for i in range(10):\n    pass", "(for (i) (call range 10) (block pass))"},
		{"for i, v in enumerate(xs):\n    print(v)",
			"(for (i v) (call enumerate xs) (block (call print v)))"},
		{"for k, v in m.items():\n    pass", "(for (k v) (call (. m items)) (block pass))"},
		{"outer: for x in xs:\n    for y in ys:\n        continue outer\n    break",
			"(label outer (for (x) xs (block (for (y) ys (block (continue outer))) (break))))"},
		{"goto done\ndone:\nreturn", "(goto done) (label done (return))"},
		{"h(\"/\", (w, r) ->\n    x := 1\n    w.Write(x)\n)", "(call h \"/\" (lambda (w r) (block (:= x 1) (call (. w Write) x))))"},
		{"f := (x: int) ->\n    print(x)\nf(1)", "(:= f (lambda ((x int)) (block (call print x)))) (call f 1)"},
		{"retry: x := f()", "(label retry (:= x (call f)))"},
		{"switch x:\n    case 1:\n        fallthrough\n    default:\n        pass",
			"(switch x (case (1) (block (fallthrough))) (default (block pass)))"},
		{"switch x:\n    case 1 | 2:\n        a\n    default:\n        b",
			"(switch x (case (1 2) (block a)) (default (block b)))"},
		{"switch type(x) as v:\n    case int | str:\n        a\n    case nil:\n        b\n    default:\n        c",
			"(typeswitch v x (case (int str) (block a)) (case (nil) (block b)) (default (block c)))"},
		{"switch type(f()):\n    case ref T:\n        a", "(typeswitch _ (call f) (case ((ref T)) (block a)))"},
		{"v, ok := x as? T", "(:= (v ok) (as? x T))"},
		{"data := f(p)?", "(:= data (? (call f p) _))"},
		{"f()? e\"load {p}: {err}\"", "(? (call f) (estring \"load \" (p \"\") \": \" (err \"\") \"\"))"},
		{"a, b = o.f()? ErrX", "(= (a b) (? (call (. o f)) ErrX))"},
		{"if f() fails as err:\n    a\nelif g() fails:\n    b",
			"(if (fails (call f) err) (block a) (block (if (fails (call g) _) (block b))))"},
		{"fails := 1", "(:= fails 1)"},
		{"go f(x)", "(go (call f x))"},
		{"defer mu.Unlock()", "(defer (call (. mu Unlock)))"},
		{"go func():\n    a", "(go (func () () (block a)))"},
		{"ch <- x + 1", "(<- ch (+ x 1))"},
		{"v, ok := <-ch", "(:= (v ok) (<- ch))"},
		{"select:\n    case v := <-a:\n        x\n    case b <- 1:\n        y\n    case <-c:\n        z\n    default:\n        w",
			"(select (case (:= v (<- a)) (block x)) (case (<- b 1) (block y)) (case (<- c) (block z)) (default (block w)))"},
		{"switch x:\n    case (a | b):\n        c", "(switch x (case ((| a b)) (block c)))"},
		{"switch:\n    case x > 0:\n        a", "(switch _ (case ((> x 0)) (block a)))"},

		// function literals (closure block rule)
		{"d := func(x: int) -> int:\n    return x * 2\nprint(d(21))",
			"(:= d (func ((x int)) (int) (block (return (* x 2))))) (call print (call d 21))"},
		{"f(\"/\", func(w: Writer):\n    w.Write(1)\n)",
			`(call f "/" (func ((w Writer)) () (block (call (. w Write) 1))))`},
		{"f(func():\n    a\n, func():\n    b\n)",
			"(call f (func () () (block a)) (func () () (block b)))"},
		{"y := f(func():\n    if a:\n        b\n) + 1",
			"(:= y (+ (call f (func () () (block (if a (block b))))) 1))"},
	}
	for _, c := range cases {
		got, err := parseBody(c.src)
		if err != nil {
			t.Errorf("parse %q: %v", c.src, err)
			continue
		}
		if got != c.want {
			t.Errorf("parse %q\n got: %s\nwant: %s", c.src, got, c.want)
		}
	}
}

func TestFile(t *testing.T) {
	src := `import fmt
import net.http
import "github.com/x/y" as y
import os, path.filepath as fp, "github.com/a/b"
from collections import Deque, Counter as C
from a import (
    B,
    D,
)

const Max = 10
var count: int

struct Point(Base):
    X, Y: float64
    Name: str @tag(json="name,omitempty", db="name")

struct Empty:
    pass

func TotalArea(*shapes: Shape) -> float64:
    return 0.0

func divmod(a, b: int) -> (int, int):
    return a / b, a % b

struct Node:
    Next: ref Node

func (r: ref Rect) Scale(f: float64):
    r.W *= f

func (n: pkg.Node) Get() -> ref ref int:
    return nil

type Celsius float64
type ID = str
type Handler func(str, *int) -> (int, error)

interface Shape:
    func Area() -> float64

interface ReadCloser(io.Reader, Closer):
    func Close() -> error

interface Empty:
    pass

func Max[T: cmp.Ordered, U](a: T) -> T:
    return a

struct Stack[T]:
    items: slice[T]

type Set[K: comparable] = dict[K, bool]

interface Number[T]:
    ~int | float64
    func Get() -> T

enum Color:
    Red
    Green = 5

enum Level(str):
    Info = "info"

func g():
    type Local int
    print(type(x))
`
	want := `(import "fmt" _)
(import "net/http" _)
(import "github.com/x/y" y)
(import "os" _)
(import "path/filepath" fp)
(import "github.com/a/b" _)
(import "collections" _ (Deque _) (Counter C))
(import "a" _ (B _) (D _))
(const Max _ 10)
(var count int _)
(struct Point (Base) (field X float64) (field Y float64) (field Name str (= json "name,omitempty") (= db "name")))
(struct Empty ())
(func TotalArea ((* shapes Shape)) (float64) (block (return 0.0)))
(func divmod ((a int) (b int)) (int int) (block (return (/ a b) (% a b))))
(struct Node () (field Next (ref Node)))
(method ((r (ref Rect))) Scale ((f float64)) () (block (*= (. r W) f)))
(method ((n (. pkg Node))) Get () ((ref (ref int))) (block (return nil)))
(type Celsius float64)
(alias ID str)
(type Handler (functype (str (* int)) (int error)))
(interface Shape () (method Area () (float64)))
(interface ReadCloser ((. io Reader) Closer) (method Close () (error)))
(interface Empty ())
(func (Max (T (. cmp Ordered)) (U _)) ((a T)) (T) (block (return a)))
(struct (Stack (T _)) () (field items (index slice T)))
(alias (Set (K comparable)) (index dict K bool))
(interface (Number (T _)) () (method Get () (T)) (types (| (~ int) float64)))
(enum Color _ (Red _) (Green 5))
(enum Level str (Info "info"))
(func g () () (block (type Local int) (call print (call type x))))`
	f, err := ParseFile("t.pun", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if got := ast.Sexp(f); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}

func TestFileErrors(t *testing.T) {
	cases := []struct{ src, want string }{
		{"func f():\n    if a: b\n", "t.pun:2:11: expected newline after ':'"},
		{"func f():\n    x := y?\n", "t.pun:2:11: ? comes after the ) of a call"},
		{"func f():\n    x := f() ?\n", "t.pun:2:14: put ? immediately after the ) of the call"},
		{"func f():\n    if a and f() fails:\n        pass\n", "t.pun:2:18: fails comes after a call that is the whole condition"},
		{"func f():\nx\n", `t.pun:2:1: expected an indented block, found "x"`},
		{"func f():\n    a\n        b\n", "t.pun:3:9: unexpected indent"},
		{"func f():\n    a, b\n", "t.pun:2:9: expected := or =, found newline"},
		{"func f():\n    a.b := 1\n", "t.pun:2:9: the left side of := must be names"},
		{"func f():\n    a, b += 1, 2\n", "t.pun:2:10: += needs one target and one value"},
		{"func f():\n    x := 1 2\n", `t.pun:2:12: expected newline, found "2"`},
		{"x := 1\n", `t.pun:1:1: expected declaration, found "x"`},
		{"func f():\n    pass\nimport fmt\n", "t.pun:3:1: imports must come before other declarations"},
		{"struct P:\n    X: int @tag(\"x\")\n", `t.pun:2:17: write tags as key="value"`},
		{"struct P:\n    X, Y: int @tag(json=\"x\")\n", "t.pun:2:15: a field with @tag cannot be in a group"},
		{"struct P:\n    X: int @json(x=\"x\")\n", "t.pun:2:12: unknown field decorator @json"},
		{"import \"\"\n", `t.pun:1:8: invalid import path ""`},
		{"func f(a, *b: int):\n    pass\n", "t.pun:1:13: a variadic parameter cannot share a type"},
		{"func f(a, b):\n    pass\n", `t.pun:1:12: expected :, found ")"`},
		{"var a, b = 1, 2\n", "t.pun:1:10: a var with several names takes a type and no value"},
		{"func f():\n    done:\n", "t.pun:3:1: label done needs a statement after it; use pass"},
		{"func f():\n    goto\n", "t.pun:2:9: expected name, found newline"},
		{"import fmt,\n", `t.pun:1:12: expected name, found newline`},
		{"func f(x):\n    pass\n", `t.pun:1:9: expected :, found ")"`},
		{"func (r) F():\n    pass\n", `t.pun:1:8: expected :, found ")"`},
		{"func f():\n    switch x:\n        case _:\n            a\n", "t.pun:3:14: use default instead of case _"},
		{"func (r: T):\n    pass\n", `t.pun:1:12: expected name, found ":"`},
	}
	for _, c := range cases {
		_, err := ParseFile("t.pun", []byte(c.src))
		if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("ParseFile(%q) error = %v, want prefix %q", c.src, err, c.want)
		}
	}
}
