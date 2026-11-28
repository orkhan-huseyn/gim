package lower

import (
	"strconv"
	"strings"
)

// unquote returns the value of a Gim string literal (docs/grammar.md §1.7).
func unquote(lit string) (string, error) {
	if strings.HasPrefix(lit, "`") {
		// As in Go, a raw string drops carriage returns (Windows line ends).
		return strings.ReplaceAll(lit[1:len(lit)-1], "\r", ""), nil
	}
	raw := strings.HasPrefix(lit, "r")
	body := strings.TrimPrefix(lit, "r")
	body = body[1 : len(body)-1]
	if raw {
		return body, nil
	}
	// The body of a one-line "..." has Go's escapes, so Go can decode it.
	return strconv.Unquote(`"` + body + `"`)
}
