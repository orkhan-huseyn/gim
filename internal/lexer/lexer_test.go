package lexer

import (
	"strings"
	"testing"
)

// render shows tokens compactly: NL, IN and DE for Newline, Indent and Dedent.
func render(toks []Token) string {
	var parts []string
	for _, t := range toks {
		switch t.Kind {
		case Newline:
			parts = append(parts, "NL")
		case Indent:
			parts = append(parts, "IN")
		case Dedent:
			parts = append(parts, "DE")
		case EOF:
			parts = append(parts, "EOF")
		default:
			parts = append(parts, t.Text)
		}
	}
	return strings.Join(parts, " ")
}

func checkTokens(t *testing.T, cases []struct{ src, want string }) {
	t.Helper()
	for _, c := range cases {
		toks, err := Lex("t.gim", []byte(c.src))
		if err != nil {
			t.Errorf("Lex(%q): %v", c.src, err)
			continue
		}
		if got := render(toks); got != c.want {
			t.Errorf("Lex(%q)\n got: %s\nwant: %s", c.src, got, c.want)
		}
	}
}

func TestTokens(t *testing.T) {
	checkTokens(t, []struct{ src, want string }{
		{"", "EOF"},
		{"x := 1\n", "x := 1 NL EOF"},
		{"x", "x NL EOF"},
		{"a //= b &^ c <<= d -> e\n", "a //= b &^ c <<= d -> e NL EOF"},
		{"a<=b>=c!=d==e\n", "a <= b >= c != d == e NL EOF"},
		{"f(x -> x * 2)\n", "f ( x -> x * 2 ) NL EOF"},
		{`{"a": 1}` + "\n", `{ "a" : 1 } NL EOF`},
		{"xs[1:3, cap=4]\n", "xs [ 1 : 3 , cap = 4 ] NL EOF"},
		{"a # comment\n", "a NL EOF"},
		{"if a:\r\n    b\r\n", "if a : NL IN b NL DE EOF"},
		{"x := `a\n  b`\n", "x := `a\n  b` NL EOF"},
	})
}

func TestKinds(t *testing.T) {
	src := `x true 1_000 0x1F 0o17 0b1 0 1.5 1e3 .5 0x1p-2 "s\"q" 's' '\n' 'é' f"{x:.2f}" ` + "`t`" + ` + ünï`
	want := []Kind{Ident, Keyword, Int, Int, Int, Int, Int, Float, Float, Float, Float,
		String, Char, Char, Char, FString, String, Op, Ident, Newline, EOF}
	toks, err := Lex("t.gim", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if len(toks) != len(want) {
		t.Fatalf("got %d tokens (%s), want %d", len(toks), render(toks), len(want))
	}
	for i, k := range want {
		if toks[i].Kind != k {
			t.Errorf("token %d %q: kind %v, want %v", i, toks[i].Text, toks[i].Kind, k)
		}
	}
}

func TestPositions(t *testing.T) {
	toks, err := Lex("t.gim", []byte("if a:\n    bc\n"))
	if err != nil {
		t.Fatal(err)
	}
	b := toks[5] // if a : NL IN bc
	if b.Text != "bc" || b.Line != 2 || b.Col != 5 {
		t.Errorf("got %+v, want bc at 2:5", b)
	}
}

func TestClosureBlocks(t *testing.T) {
	checkTokens(t, []struct{ src, want string }{
		// closure as the only argument
		{"f(func():\n    x\n)\ny\n",
			"f ( func ( ) : NL IN x NL DE ) NL y NL EOF"},
		// more arguments after the closure
		{"f(func():\n    x\n, 1)\n",
			"f ( func ( ) : NL IN x NL DE , 1 ) NL EOF"},
		// closure at statement level is an ordinary block
		{"d := func():\n    x\ny\n",
			"d := func ( ) : NL IN x NL DE y NL EOF"},
		// the closing line can be less indented than the base
		{"if a:\n    f(\n        func():\n            x\n    )\n",
			"if a : NL IN f ( func ( ) : NL IN x NL DE ) NL DE EOF"},
		// nested block inside a closure
		{"f(func():\n    if a:\n        b\n    c\n)\n",
			"f ( func ( ) : NL IN if a : NL IN b NL DE c NL DE ) NL EOF"},
		// closure inside a closure
		{"f(func():\n    g(func():\n        x\n    )\n)\n",
			"f ( func ( ) : NL IN g ( func ( ) : NL IN x NL DE ) NL DE ) NL EOF"},
		// a ':' followed by a comment still starts the block
		{"f(func(): # c\n    x\n)\n",
			"f ( func ( ) : NL IN x NL DE ) NL EOF"},
	})
}

func TestErrors(t *testing.T) {
	cases := []struct{ src, want string }{
		{"if a:\n\tb\n", "t.gim:2:1: tab in indentation"},
		{"if a:\n    b\n  c\n", "t.gim:3:3: unindent does not match"},
		{"f(\n", "t.gim:1:2: unclosed ("},
		{"f(]\n", "t.gim:1:3: unexpected ]"},
		{"a)\n", "t.gim:1:2: unexpected )"},
		{"\"abc\n", "t.gim:1:1: unterminated string"},
		{"\"\"\"abc\"\"\"\n", "t.gim:1:1: Gim has no triple-quoted strings"},
		{"`abc\n", "t.gim:1:1: unterminated string"},
		{"x := r\"\\d\"\n", "t.gim:1:6: Gim has no r\"...\" strings; use `...` for a raw string"},
		{"'ab'\n", "t.gim:1:1: invalid char literal 'ab'"},
		{"''\n", "t.gim:1:1: invalid char literal ''"},
		{"'a\n", "t.gim:1:1: unterminated char literal"},
		{"0755\n", "t.gim:1:1: invalid number \"0755\": use 0o for octal"},
		{"1.2.3\n", "t.gim:1:1: invalid number"},
		{"1i\n", "t.gim:1:1: invalid number"},
		{"a $ b\n", "t.gim:1:3: unexpected character '$'"},
		{"f(func():\n    x)\n", "t.gim:2:6: unexpected )"},
	}
	for _, c := range cases {
		_, err := Lex("t.gim", []byte(c.src))
		if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("Lex(%q) error = %v, want prefix %q", c.src, err, c.want)
		}
	}
}
