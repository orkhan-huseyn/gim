package lower

import (
	goast "go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"github.com/orkhan-huseyn/gim/internal/ast"
)

// fstring lowers f"..." to fmt.Sprintf and e"..." to fmt.Errorf, or to a
// string and errors.New when there are no values. For e"...", pass 2 turns
// the %v of each error value into %w (see wrapErrors).
func (l *lowerer) fstring(f *ast.FString) goast.Expr {
	text := make([]string, len(f.Text))
	for i, t := range f.Text {
		text[i] = l.str(f, `"`+t+`"`)
	}
	if len(f.Values) == 0 {
		lit := &goast.BasicLit{Kind: token.STRING, Value: strconv.Quote(text[0])}
		if f.Error {
			return &goast.CallExpr{Fun: &goast.SelectorExpr{X: id(l.pkg("errors")), Sel: id("New")}, Args: []goast.Expr{lit}}
		}
		return lit
	}
	var format strings.Builder
	args := []goast.Expr{nil}
	for i, v := range f.Values {
		format.WriteString(strings.ReplaceAll(text[i], "%", "%%"))
		spec := f.Specs[i]
		if spec == "" {
			spec = "v"
		}
		format.WriteString("%" + spec)
		args = append(args, l.expr(v))
	}
	format.WriteString(strings.ReplaceAll(text[len(text)-1], "%", "%%"))
	args[0] = &goast.BasicLit{Kind: token.STRING, Value: strconv.Quote(format.String())}
	fn := "Sprintf"
	if f.Error {
		fn = "Errorf"
		args[0] = placeholder("__gim_fmt", args[0])
	}
	return &goast.CallExpr{Fun: &goast.SelectorExpr{X: id(l.pkg("fmt")), Sel: id(fn)}, Args: args}
}

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

// wrapErrors finishes fmt.Errorf(__gim_fmt(format), args...) from pass 1:
// each %v whose argument is an error becomes %w, so the error is wrapped.
func wrapErrors(c *goast.CallExpr, info *types.Info) {
	if len(c.Args) == 0 {
		return
	}
	arg, ok := placeholderArg(c.Args[0], "__gim_fmt")
	if !ok {
		return
	}
	lit := arg.(*goast.BasicLit)
	format, _ := strconv.Unquote(lit.Value)
	var out strings.Builder
	n := 0 // the index of the next verb's argument
	for i := 0; i < len(format); i++ {
		out.WriteByte(format[i])
		if format[i] != '%' {
			continue
		}
		if format[i+1] == '%' {
			out.WriteByte('%')
			i++
			continue
		}
		n++
		if format[i+1] == 'v' && n < len(c.Args) {
			if t := info.TypeOf(c.Args[n]); t != nil && types.Implements(t, errorType) {
				out.WriteByte('w')
				i++
			}
		}
	}
	lit.Value = strconv.Quote(out.String())
	c.Args[0] = lit
}
