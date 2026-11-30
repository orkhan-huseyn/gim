package ast

import (
	"fmt"
	"strconv"
	"strings"
)

// Sexp formats a Node or *File as an S-expression, for tests and debugging. A nil node is
// "_". A File has one import or declaration per line.
func Sexp(n any) string {
	switch n := n.(type) {
	case nil:
		return "_"
	case *Ident:
		if n == nil {
			return "_"
		}
		return n.Name
	case *BasicLit:
		return n.Value
	case *FString:
		name := "fstring"
		if n.Error {
			name = "estring"
		}
		parts := []string{strconv.Quote(n.Text[0])}
		for i, v := range n.Values {
			parts = append(parts, list("", Sexp(v), strconv.Quote(n.Specs[i])), strconv.Quote(n.Text[i+1]))
		}
		return list(name, parts...)
	case *UnaryExpr:
		return list(n.Op, Sexp(n.X))
	case *BinaryExpr:
		return list(n.Op, Sexp(n.X), Sexp(n.Y))
	case *NamedExpr:
		return list(":=", Sexp(n.Name), Sexp(n.Value))
	case *SelectorExpr:
		return list(".", Sexp(n.X), Sexp(n.Sel))
	case *IndexExpr:
		return list("index", Sexp(n.X), exprs(n.Indices))
	case *SliceExpr:
		return list("slice", Sexp(n.X), Sexp(n.Lo), Sexp(n.Hi), Sexp(n.Cap))
	case *CallExpr:
		return list("call", Sexp(n.Fun), exprs(n.Args))
	case *KeywordArg:
		return list("=", Sexp(n.Name), Sexp(n.Value))
	case *TypeAssertExpr:
		if n.OK {
			return list("as?", Sexp(n.X), Sexp(n.Type))
		}
		return list("as", Sexp(n.X), Sexp(n.Type))
	case *TryExpr:
		return list("?", Sexp(n.Call), Sexp(n.Err))
	case *FailsExpr:
		return list("fails", Sexp(n.Call), Sexp(n.Name))
	case *StarExpr:
		return list("*", Sexp(n.X))
	case *ListLit:
		return list("list", exprs(n.Elts))
	case *DictLit:
		var kvs []string
		for i := range n.Keys {
			kvs = append(kvs, list(":", Sexp(n.Keys[i]), Sexp(n.Values[i])))
		}
		return list("dict", kvs...)
	case *SetLit:
		return list("set", exprs(n.Elts))
	case *SetComp:
		return list("setcomp", Sexp(n.Elt), comps(n.Clauses))
	case *ListComp:
		return list("listcomp", Sexp(n.Elt), comps(n.Clauses))
	case *DictComp:
		return list("dictcomp", Sexp(n.Key), Sexp(n.Value), comps(n.Clauses))
	case *Lambda:
		if n.Block != nil {
			return list("lambda", params(n.Params), block(n.Block))
		}
		return list("lambda", params(n.Params), Sexp(n.Body))
	case *FuncLit:
		return list("func", params(n.Sig.Params), list("", exprs(n.Sig.Results)), block(n.Body))
	case *FuncType:
		return list("functype", list("", exprs(n.Params)), list("", exprs(n.Results)))

	case *ExprStmt:
		return Sexp(n.X)
	case *AssignStmt:
		return list(n.Op, group(n.Lhs), group(n.Rhs))
	case *ReturnStmt:
		return list("return", exprs(n.Results))
	case *BranchStmt:
		if n.Label == nil {
			return list(n.Tok)
		}
		return list(n.Tok, Sexp(n.Label))
	case *PassStmt:
		return "pass"
	case *IfStmt:
		if n.Else == nil {
			return list("if", Sexp(n.Cond), block(n.Body))
		}
		return list("if", Sexp(n.Cond), block(n.Body), block(n.Else))
	case *WhileStmt:
		return list("while", Sexp(n.Cond), block(n.Body))
	case *ForStmt:
		return list("for", idents(n.Targets), Sexp(n.Iter), block(n.Body))
	case *SwitchStmt:
		var cs []string
		for _, c := range n.Cases {
			if c.Values == nil {
				cs = append(cs, list("default", block(c.Body)))
			} else {
				cs = append(cs, list("case", list("", exprs(c.Values)), block(c.Body)))
			}
		}
		if n.TypeSwitch {
			return list("typeswitch", Sexp(n.Bind), Sexp(n.Subject), strings.Join(cs, " "))
		}
		return list("switch", Sexp(n.Subject), strings.Join(cs, " "))
	case *CallStmt:
		return list(n.Tok, Sexp(n.Call))
	case *SendStmt:
		return list("<-", Sexp(n.Chan), Sexp(n.Value))
	case *SelectStmt:
		var cs []string
		for _, c := range n.Cases {
			if c.Comm == nil {
				cs = append(cs, list("default", block(c.Body)))
			} else {
				cs = append(cs, list("case", Sexp(c.Comm), block(c.Body)))
			}
		}
		return list("select", cs...)
	case *LabeledStmt:
		return list("label", Sexp(n.Label), Sexp(n.Stmt))

	case *VarDecl:
		names := idents(n.Names)
		if len(n.Names) == 1 {
			names = n.Names[0].Name
		}
		return list("var", names, Sexp(n.Type), Sexp(n.Value))
	case *ConstDecl:
		return list("const", Sexp(n.Name), Sexp(n.Type), Sexp(n.Value))
	case *FuncDecl:
		if n.Recv != nil {
			return list("method", params([]*Param{n.Recv}), Sexp(n.Name), params(n.Sig.Params), list("", exprs(n.Sig.Results)), block(n.Body))
		}
		return list("func", generic(n.Name, n.TypeParams), params(n.Sig.Params), list("", exprs(n.Sig.Results)), block(n.Body))
	case *StructDecl:
		fields := []string{generic(n.Name, n.TypeParams), list("", exprs(n.Embeds))}
		for _, f := range n.Fields {
			field := []string{Sexp(f.Name), Sexp(f.Type)}
			for _, tag := range f.Tags {
				field = append(field, Sexp(tag))
			}
			fields = append(fields, list("field", field...))
		}
		return list("struct", fields...)
	case *TypeDecl:
		if n.Alias {
			return list("alias", generic(n.Name, n.TypeParams), Sexp(n.Type))
		}
		return list("type", generic(n.Name, n.TypeParams), Sexp(n.Type))
	case *EnumDecl:
		s := []string{Sexp(n.Name), Sexp(n.Base)}
		for _, m := range n.Members {
			s = append(s, list("", Sexp(m.Name), Sexp(m.Value)))
		}
		return list("enum", s...)
	case *InterfaceDecl:
		s := []string{generic(n.Name, n.TypeParams), list("", exprs(n.Embeds))}
		for _, m := range n.Methods {
			s = append(s, list("method", Sexp(m.Name), params(m.Sig.Params), list("", exprs(m.Sig.Results))))
		}
		for _, t := range n.Types {
			s = append(s, list("types", Sexp(t)))
		}
		return list("interface", s...)
	case *Import:
		s := []string{fmt.Sprintf("%q", n.Path), Sexp(n.Alias)}
		for _, in := range n.Names {
			s = append(s, list("", Sexp(in.Name), Sexp(in.Alias)))
		}
		return list("import", s...)
	case *File:
		var lines []string
		for _, im := range n.Imports {
			lines = append(lines, Sexp(im))
		}
		for _, d := range n.Decls {
			lines = append(lines, Sexp(d))
		}
		return strings.Join(lines, "\n")
	}
	panic(fmt.Sprintf("ast.Sexp: unexpected node %T", n))
}

// list makes "(head a b)", leaving out empty parts. An empty head makes "(a b)".
func list(head string, parts ...string) string {
	var s []string
	if head != "" {
		s = append(s, head)
	}
	for _, p := range parts {
		if p != "" {
			s = append(s, p)
		}
	}
	return "(" + strings.Join(s, " ") + ")"
}

// exprs joins the expressions with spaces.
func exprs(xs []Expr) string {
	s := make([]string, len(xs))
	for i, x := range xs {
		s[i] = Sexp(x)
	}
	return strings.Join(s, " ")
}

// group is a single expression as is, or a list of several in parentheses.
func group(xs []Expr) string {
	if len(xs) == 1 {
		return Sexp(xs[0])
	}
	return list("", exprs(xs))
}

func idents(ids []*Ident) string {
	s := make([]string, len(ids))
	for i, id := range ids {
		s[i] = id.Name
	}
	return list("", s...)
}

func block(stmts []Stmt) string {
	s := make([]string, len(stmts))
	for i, st := range stmts {
		s[i] = Sexp(st)
	}
	return list("block", s...)
}

func comps(cs []*Comp) string {
	s := make([]string, len(cs))
	for i, c := range cs {
		if c.Targets == nil {
			s[i] = list("if", Sexp(c.X))
		} else {
			s[i] = list("for", idents(c.Targets), Sexp(c.X))
		}
	}
	return strings.Join(s, " ")
}

// params formats parameters as (a (b int) (* c int)).
func params(ps []*Param) string {
	s := make([]string, len(ps))
	for i, p := range ps {
		switch {
		case p.Variadic:
			s[i] = list("*", p.Name.Name, Sexp(p.Type))
		case p.Type == nil:
			s[i] = p.Name.Name
		default:
			s[i] = list("", p.Name.Name, Sexp(p.Type))
		}
	}
	return list("", s...)
}

// generic is the name of a declaration, with its type parameters if any:
// (Max (T cmp.Ordered)).
func generic(name *Ident, tps []*TypeParam) string {
	if len(tps) == 0 {
		return Sexp(name)
	}
	s := []string{Sexp(name)}
	for _, tp := range tps {
		s = append(s, list("", Sexp(tp.Name), Sexp(tp.Constraint)))
	}
	return list("", s...)
}
