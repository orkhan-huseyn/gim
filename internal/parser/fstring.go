package parser

import (
	"strings"

	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/lexer"
)

// fstring parses the token of f"..." or e"...": literal text, {Expression}
// and {Expression:spec}, where spec is a Go fmt verb without %.
func (p *parser) fstring(t lexer.Token) *ast.FString {
	f := &ast.FString{Pos: pos(t), Error: t.Text[0] == 'e'}
	body := t.Text[2 : len(t.Text)-1]
	col := t.Col + 2 // the column of body[0]
	var text strings.Builder
	for i := 0; i < len(body); i++ {
		switch c := body[i]; {
		case c == '\\' && i+1 < len(body):
			text.WriteString(body[i : i+2])
			i++
		case strings.HasPrefix(body[i:], "{{"), strings.HasPrefix(body[i:], "}}"):
			text.WriteByte(c)
			i++
		case c == '}':
			p.errorf(lexer.Token{Line: t.Line, Col: col + i}, "single } in a string with values; write }} for a brace")
		case c == '{':
			end := closingBrace(body, i)
			if end < 0 {
				p.errorf(lexer.Token{Line: t.Line, Col: col + i}, "{ has no closing }")
			}
			inside := body[i+1 : end]
			spec := ""
			if colon := topLevelColon(inside); colon >= 0 {
				inside, spec = inside[:colon], inside[colon+1:]
				if !validSpec(spec) {
					p.errorf(lexer.Token{Line: t.Line, Col: col + i + 2 + colon}, "invalid format spec %q; write a Go fmt verb such as .2f, d or q", spec)
				}
			}
			f.Text = append(f.Text, text.String())
			text.Reset()
			f.Values = append(f.Values, p.subExpr(inside, t.Line, col+i+1))
			f.Specs = append(f.Specs, spec)
			i = end
		default:
			text.WriteByte(c)
		}
	}
	f.Text = append(f.Text, text.String())
	return f
}

// subExpr parses src, the text inside {...} of an f-string, which starts at
// line, col of the file.
func (p *parser) subExpr(src string, line, col int) ast.Expr {
	trimmed := strings.TrimLeft(src, " ")
	col += len(src) - len(trimmed)
	if strings.TrimSpace(trimmed) == "" {
		p.errorf(lexer.Token{Line: line, Col: col}, "empty {} in a string with values")
	}
	toks, err := lexer.Lex(p.file, []byte(trimmed))
	if err != nil {
		e := err.(*lexer.Error)
		e.Line, e.Col = line, col+e.Col-1
		panic(e)
	}
	for i := range toks {
		toks[i].Line, toks[i].Col = line, col+toks[i].Col-1
	}
	sub := &parser{file: p.file, toks: toks}
	x := sub.expr()
	sub.got(lexer.Newline)
	sub.expectEOF()
	return x
}

// closingBrace returns the index of the } that closes the { at s[open], or -1.
func closingBrace(s string, open int) int {
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '{', '(', '[':
			depth++
		case '}', ')', ']':
			depth--
			if depth == 0 {
				return i
			}
		case '\'':
			// Skip a char literal, so '}' does not close the value.
			for i++; i < len(s) && s[i] != '\''; i++ {
				if s[i] == '\\' {
					i++
				}
			}
		}
	}
	return -1
}

// topLevelColon returns the index of the first : outside brackets, or -1.
func topLevelColon(s string) int {
	depth := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '{', '(', '[':
			depth++
		case '}', ')', ']':
			depth--
		case ':':
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// validSpec reports whether spec is a Go fmt verb without %, such as .2f.
func validSpec(spec string) bool {
	if spec == "" || strings.ContainsAny(spec, "% ") {
		return false
	}
	last := spec[len(spec)-1]
	return last >= 'a' && last <= 'z' || last >= 'A' && last <= 'Z'
}
