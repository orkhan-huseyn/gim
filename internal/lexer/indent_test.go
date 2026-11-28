package lexer

import (
	"strings"
	"testing"
)

func TestIndentation(t *testing.T) {
	checkTokens(t, []struct{ src, want string }{
		// plain blocks
		{"a\nb\n", "a NL b NL EOF"},
		{"if a:\n  b\n", "if a : NL IN b NL DE EOF"},
		{"if a:\n        b\n", "if a : NL IN b NL DE EOF"},
		{"if a:\n    b\n    c\n", "if a : NL IN b NL c NL DE EOF"},
		{"if a:\n    b", "if a : NL IN b NL DE EOF"},
		{"if a:\n    if b:\n        c\nd\n", "if a : NL IN if b : NL IN c NL DE DE d NL EOF"},
		{"if a:\n    if b:\n        c\n    d\n", "if a : NL IN if b : NL IN c NL DE d NL DE EOF"},
		{"if a:\n if b:\n  if c:\n   d\n", "if a : NL IN if b : NL IN if c : NL IN d NL DE DE DE EOF"},
		{"if a:\n  if b:\n      c\n  d\n", "if a : NL IN if b : NL IN c NL DE d NL DE EOF"},
		{"a\n    b\n", "a NL IN b NL DE EOF"}, // the parser rejects the unexpected indent
		{"if a:\n    b\nelse:\n    c\n", "if a : NL IN b NL DE else : NL IN c NL DE EOF"},
		{"if a:\n    b\nelif c:\n    d\nelse:\n    e\n",
			"if a : NL IN b NL DE elif c : NL IN d NL DE else : NL IN e NL DE EOF"},
		{"while a:\n    for x in y:\n        b\n", "while a : NL IN for x in y : NL IN b NL DE DE EOF"},
		{"func f():\n    a\nfunc g():\n    b\n", "func f ( ) : NL IN a NL DE func g ( ) : NL IN b NL DE EOF"},
		{"struct P:\n    X: int\n    Y: int\n", "struct P : NL IN X : int NL Y : int NL DE EOF"},
		{"switch x:\n    case 1:\n        a\n    default:\n        b\n",
			"switch x : NL IN case 1 : NL IN a NL DE default : NL IN b NL DE DE EOF"},

		// blank and comment lines
		{"\n\na\n", "a NL EOF"},
		{"# hi\na\n", "a NL EOF"},
		{"if a:\n    b\n\n    c\n", "if a : NL IN b NL c NL DE EOF"},
		{"if a:\n    b\n        \n    c\n", "if a : NL IN b NL c NL DE EOF"},
		{"if a:\n    b\n# x\n    c\n", "if a : NL IN b NL c NL DE EOF"},
		{"if a:\n    b\n            # x\n    c\n", "if a : NL IN b NL c NL DE EOF"},
		{"if a:\n    b\n\n\n", "if a : NL IN b NL DE EOF"},

		// line joining inside brackets
		{"x := (1 +\n        2)\n", "x := ( 1 + 2 ) NL EOF"},
		{"if a:\n    f(1,\n2)\n    b\n", "if a : NL IN f ( 1 , 2 ) NL b NL DE EOF"},
		{"if a:\n    f(1,\n      2)\nb\n", "if a : NL IN f ( 1 , 2 ) NL DE b NL EOF"},
		{"xs := [\n    1,\n    2,\n]\n", "xs := [ 1 , 2 , ] NL EOF"},
		{"m := {\n    \"a\": 1,\n}\n", `m := { "a" : 1 , } NL EOF`},
		{"f([\n  1,\n], {\n})\n", "f ( [ 1 , ] , { } ) NL EOF"},
		{"f(1,\n\n  # c\n  2)\n", "f ( 1 , 2 ) NL EOF"},
		{"f(\n    x -> x,\n)\n", "f ( x -> x , ) NL EOF"},
		// a ':' at the end of a line inside brackets always starts a block
		{"f(a[1:\n2])\n", "f ( a [ 1 : NL 2 ] ) NL EOF"},

		// closure blocks
		{"f(func(x: int) -> int:\n    return x\n)\n",
			"f ( func ( x : int ) -> int : NL IN return x NL DE ) NL EOF"},
		{"y := f(func():\n    x\n) + 1\n", "y := f ( func ( ) : NL IN x NL DE ) + 1 NL EOF"},
		{"f(func():\n    a\n, func():\n    b\n)\n",
			"f ( func ( ) : NL IN a NL DE , func ( ) : NL IN b NL DE ) NL EOF"},
		{"f(func():\n    a\n\n# c\n    b\n)\n", "f ( func ( ) : NL IN a NL b NL DE ) NL EOF"},
		{"f(func():\n    if a:\n        b\n)\n", "f ( func ( ) : NL IN if a : NL IN b NL DE DE ) NL EOF"},
		{"func main():\n    go(func():\n        x\n    )\n    y\n",
			"func main ( ) : NL IN go ( func ( ) : NL IN x NL DE ) NL y NL DE EOF"},
		{"fs := [func():\n    a\n]\n", "fs := [ func ( ) : NL IN a NL DE ] NL EOF"},
		{"f(func():\n    g(1,\n2)\n)\n", "f ( func ( ) : NL IN g ( 1 , 2 ) NL DE ) NL EOF"},
		{"func main():\n    d := func():\n        x\n    y\n",
			"func main ( ) : NL IN d := func ( ) : NL IN x NL DE y NL DE EOF"},
		{"x := f(a,\n    b, func():\n        c\n    )\n", "x := f ( a , b , func ( ) : NL IN c NL DE ) NL EOF"},
	})
}

func TestIndentationErrors(t *testing.T) {
	cases := []struct{ src, want string }{
		{"if a:\n  \tb\n", "t.gim:2:3: tab in indentation"},
		{"a\n\t\nb\n", "t.gim:2:1: tab in indentation"},
		{"if a:\n    if b:\n        c\n      d\n", "t.gim:4:7: unindent does not match"},
		{"f(func():\n        a\n    b\n)\n", "t.gim:3:5: unindent does not match"},
		{"m := {\"a\":\n    1}\n", "t.gim:2:6: unexpected }"},
		{"f(func():\n    a\n", "t.gim:1:2: unclosed ("},
	}
	for _, c := range cases {
		_, err := Lex("t.gim", []byte(c.src))
		if err == nil || !strings.HasPrefix(err.Error(), c.want) {
			t.Errorf("Lex(%q) error = %v, want prefix %q", c.src, err, c.want)
		}
	}
}
