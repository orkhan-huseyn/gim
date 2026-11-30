package parser

import (
	"strings"
	"testing"

	"github.com/orkhan-huseyn/pun/internal/ast"
)

func TestExpr(t *testing.T) {
	cases := []struct{ src, want string }{
		// operands
		{"x", "x"},
		{"42", "42"},
		{`"s"`, `"s"`},
		{`f"{x}"`, `(fstring "" (x "") "")`},
		{`f"a {x + 1:.2f} b {{c}} {m['}']}"`, `(fstring "a " ((+ x 1) ".2f") " b {c} " ((index m '}') "") "")`},
		{`f"{xs[1:2]:v}\n"`, `(fstring "" ((slice xs 1 2 _) "v") "\\n")`},
		{`e"open {path}: {err}"`, `(estring "open " (path "") ": " (err "") "")`},
		{`e"failed"`, `(estring "failed")`},
		{"nil", "nil"},
		{"(x)", "x"},

		// precedence (§6.1)
		{"a + b * c", "(+ a (* b c))"},
		{"a * b + c", "(+ (* a b) c)"},
		{"a - b - c", "(- (- a b) c)"},
		{"a / b % c", "(% (/ a b) c)"},
		{"a | b ^ c & d", "(| a (^ b (& c d)))"},
		{"x as int + 1", "(+ (as x int) 1)"},
		{"a * b as T", "(* a (as b T))"},
		{"-x as T", "(as (- x) T)"},
		{"x as? ref pkg.T", "(as? x (ref (. pkg T)))"},
		{"x as A as B", "(as (as x A) B)"},
		{"a & b &^ c", "(&^ (& a b) c)"},
		{"a << 1 + b", "(<< a (+ 1 b))"},
		{"a + b == c", "(== (+ a b) c)"},
		{"a | b < c", "(< (| a b) c)"},
		{"a or b and c", "(or a (and b c))"},
		{"not a == b", "(not (== a b))"},
		{"not not a", "(not (not a))"},
		{"a and not b or c", "(or (and a (not b)) c)"},
		{"-a * b", "(* (- a) b)"},
		{"^a", "(^ a)"},
		{"-x.y", "(- (. x y))"},

		// ref and deref
		{"ref x", "(ref x)"},
		{"deref p.Next", "(deref (. p Next))"},
		{"ref Node(Value=1)", "(ref (call Node (= Value 1)))"},
		{"deref deref pp", "(deref (deref pp))"},
		{"deref p + 1", "(+ (deref p) 1)"},
		{"slice[ref Node]()", "(call (index slice (ref Node)))"},

		// comparisons
		{"x in xs", "(in x xs)"},
		{"x not in xs", "(not in x xs)"},
		{"p is nil", "(is p nil)"},
		{"p is not nil", "(is not p nil)"},

		// primary expressions
		{"a.b.c", "(. (. a b) c)"},
		{"f()", "(call f)"},
		{"f(a, b,)", "(call f a b)"},
		{"f(*xs)", "(call f (* xs))"},
		{"Point(X=1, Y=2)", "(call Point (= X 1) (= Y 2))"},
		{"f(a)(b)", "(call (call f a) b)"},
		{"xs[0]", "(index xs 0)"},
		{"m[a, b]", "(index m a b)"},
		{"xs[1:3]", "(slice xs 1 3 _)"},
		{"xs[:3]", "(slice xs _ 3 _)"},
		{"xs[1:]", "(slice xs 1 _ _)"},
		{"xs[:]", "(slice xs _ _ _)"},
		{"xs[1:3, cap=4]", "(slice xs 1 3 4)"},
		{"slice[int]()", "(call (index slice int))"},
		{"dict[str, slice[int]]()", "(call (index dict str (index slice int)))"},
		{"heapq.NewHeapByKey[User](u -> u.Age)",
			"(call (index (. heapq NewHeapByKey) User) (lambda (u) (. u Age)))"},
		{"(v := f()) > 0", "(> (:= v (call f)) 0)"},

		// literals
		{"[]", "(list)"},
		{"[1, 2,]", "(list 1 2)"},
		{"{}", "(dict)"},
		{`{"a": 1, "b": 2}`, `(dict (: "a" 1) (: "b" 2))`},
		{"[\n    1,\n    2,\n]", "(list 1 2)"},
		{`{"a", "b",}`, `(set "a" "b")`},
		{"{x}", "(set x)"},

		// comprehensions
		{"[x * 2 for x in xs]", "(listcomp (* x 2) (for (x) xs))"},
		{"[x for x in xs if x > 0]", "(listcomp x (for (x) xs) (if (> x 0)))"},
		{"[i + v for i, v in enumerate(xs)]", "(listcomp (+ i v) (for (i v) (call enumerate xs)))"},
		{"[x * y for x in a for y in b if x if y]",
			"(listcomp (* x y) (for (x) a) (for (y) b) (if x) (if y))"},
		{"{k: len(k) for k in names}", "(dictcomp k (call len k) (for (k) names))"},
		{"{w for w in words if w}", "(setcomp w (for (w) words) (if w))"},
		{"[x for x in a or b]", "(listcomp x (for (x) (or a b)))"},

		// lambdas
		{"x -> x * 2", "(lambda (x) (* x 2))"},
		{"(a, b) -> a + b", "(lambda (a b) (+ a b))"},
		{"() -> print(1)", "(lambda () (call print 1))"},
		{"(a: int, b: int) -> a + b", "(lambda ((a int) (b int)) (+ a b))"},
		{"(f: func(int) -> str) -> f", "(lambda ((f (functype (int) (str)))) f)"},
		{"x -> y -> x + y", "(lambda (x) (lambda (y) (+ x y)))"},
		{"f((a, b) -> a.Age - b.Age)", "(call f (lambda (a b) (- (. a Age) (. b Age))))"},
		{"(x)", "x"},
		{"(x) + 1", "(+ x 1)"},
	}
	for _, c := range cases {
		x, err := ParseExpr(c.src)
		if err != nil {
			t.Errorf("ParseExpr(%q): %v", c.src, err)
			continue
		}
		if got := ast.Sexp(x); got != c.want {
			t.Errorf("ParseExpr(%q)\n got: %s\nwant: %s", c.src, got, c.want)
		}
	}
}

func TestExprErrors(t *testing.T) {
	cases := []struct{ src, want string }{
		{"a < b < c", "expr:1:7: comparisons cannot be chained"},
		{"a +", "expr:1:4: expected expression, found newline"},
		{"f(a b)", `expr:1:5: expected ), found "b"`},
		{"xs[1:2, size=3]", `expr:1:9: expected cap=, found "size"`},
		{"a.1", `expr:1:2: unexpected ".1"`},
		{"a b", `expr:1:3: unexpected "b"`},
		{"(a + b) -> a", `expr:1:4: expected ), found "+"`},
		{"[x for]", `expr:1:7: expected name, found "]"`},
		{`f"a } b"`, "expr:1:5: single } in a string with values"},
		{`f"a {x"`, "expr:1:5: { has no closing }"},
		{`f"{ }"`, "expr:1:5: empty {} in a string with values"},
		{`f"{x:5}"`, `expr:1:6: invalid format spec "5"`},
		{`f"ab {x +}"`, "expr:1:10: expected expression"},
	}
	for _, c := range cases {
		_, err := ParseExpr(c.src)
		if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("ParseExpr(%q) error = %v, want prefix %q", c.src, err, c.want)
		}
	}
}
