package lower

import (
	"strconv"
	"strings"
)

// unquote returns the value of a Gim string literal (docs/grammar.md §1.7).
func unquote(lit string) (string, error) {
	raw := strings.HasPrefix(lit, "r")
	lit = strings.TrimPrefix(lit, "r")
	q := 1
	if len(lit) >= 6 && (strings.HasPrefix(lit, `"""`) || strings.HasPrefix(lit, `'''`)) {
		q = 3
	}
	body := lit[q : len(lit)-q]
	if raw {
		return body, nil
	}
	// Rewrite the body as the body of a Go "..." literal, then let strconv decode it.
	var b strings.Builder
	for i := 0; i < len(body); i++ {
		switch c := body[i]; {
		case c == '\\' && i+1 < len(body):
			if body[i+1] == '\'' {
				b.WriteByte('\'')
			} else {
				b.WriteString(body[i : i+2])
			}
			i++
		case c == '"':
			b.WriteString(`\"`)
		case c == '\n':
			b.WriteString(`\n`)
		default:
			b.WriteByte(c)
		}
	}
	return strconv.Unquote(`"` + b.String() + `"`)
}
