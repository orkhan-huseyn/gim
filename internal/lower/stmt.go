package lower

import (
	"fmt"
	goast "go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/orkhan-huseyn/pun/internal/ast"
	"github.com/orkhan-huseyn/pun/internal/lexer"
)

// block lowers statements. Each one is preceded by a line marker (see marker).
func (l *lowerer) block(stmts []ast.Stmt) *goast.BlockStmt {
	b := &goast.BlockStmt{}
	outer := l.errDeclared
	l.errDeclared = false
	defer func() { l.errDeclared = outer }()
	for _, s := range stmts {
		b.List = append(b.List, &goast.ExprStmt{X: id(fmt.Sprintf("%s%d", marker, s.Position().Line))})
		b.List = append(b.List, l.stmt(s)...)
	}
	return b
}

func (l *lowerer) stmt(s ast.Stmt) []goast.Stmt {
	switch s := s.(type) {
	case *ast.ExprStmt:
		if t, ok := s.X.(*ast.TryExpr); ok {
			return l.try(t, nil, "")
		}
		return []goast.Stmt{&goast.ExprStmt{X: l.expr(s.X)}}
	case *ast.AssignStmt:
		if t, ok := s.Rhs[0].(*ast.TryExpr); ok && len(s.Rhs) == 1 && (s.Op == ":=" || s.Op == "=") {
			return l.try(t, s.Lhs, s.Op)
		}
		if a, ok := s.Rhs[0].(*ast.TypeAssertExpr); ok && a.OK && len(s.Lhs) == 2 && len(s.Rhs) == 1 {
			rhs := &goast.TypeAssertExpr{X: paren(l.expr(a.X)), Type: l.typ(a.Type)}
			return []goast.Stmt{&goast.AssignStmt{Lhs: l.exprs(s.Lhs), Tok: goTokens[s.Op], Rhs: []goast.Expr{rhs}}}
		}
		if s.Op == ":=" {
			for _, r := range s.Rhs {
				l.emptyLitNeedsType(r) // x := [] has no target to take a type from
			}
		}
		return []goast.Stmt{&goast.AssignStmt{Lhs: l.exprs(s.Lhs), Tok: goTokens[s.Op], Rhs: l.exprs(s.Rhs)}}
	case *ast.ReturnStmt:
		return []goast.Stmt{&goast.ReturnStmt{Results: l.exprs(s.Results)}}
	case *ast.BranchStmt:
		toks := map[string]token.Token{"break": token.BREAK, "continue": token.CONTINUE, "fallthrough": token.FALLTHROUGH, "goto": token.GOTO}
		b := &goast.BranchStmt{Tok: toks[s.Tok]}
		if s.Label != nil {
			b.Label = id(s.Label.Name)
		}
		return []goast.Stmt{b}
	case *ast.PassStmt:
		return nil
	case *ast.IfStmt:
		return []goast.Stmt{l.ifStmt(s)}
	case *ast.WhileStmt:
		loop := &goast.ForStmt{Cond: l.expr(s.Cond), Body: l.block(s.Body)}
		if id, ok := s.Cond.(*ast.Ident); ok && id.Name == "true" {
			loop.Cond = nil // for {}: Go counts it as a terminating statement, for true {} not
		}
		return []goast.Stmt{loop}
	case *ast.ForStmt:
		return []goast.Stmt{l.forStmt(s)}
	case *ast.SwitchStmt:
		if s.TypeSwitch {
			return []goast.Stmt{l.typeSwitch(s)}
		}
		sw := &goast.SwitchStmt{Body: &goast.BlockStmt{}}
		if s.Subject != nil {
			sw.Tag = l.expr(s.Subject)
		}
		for _, c := range s.Cases {
			sw.Body.List = append(sw.Body.List, &goast.CaseClause{List: l.exprs(c.Values), Body: l.block(c.Body).List})
		}
		return []goast.Stmt{sw}
	case *ast.CallStmt:
		var call goast.Expr
		switch c := s.Call.(type) {
		case *ast.CallExpr:
			call = l.expr(c)
		case *ast.FuncLit:
			call = &goast.CallExpr{Fun: l.expr(c)}
		default:
			l.errorf(s.Call, "%s needs a function call or a func block", s.Tok)
		}
		if _, ok := call.(*goast.CallExpr); !ok {
			l.errorf(s.Call, "%s needs a function call, not a struct literal", s.Tok)
		}
		if s.Tok == "go" {
			return []goast.Stmt{&goast.GoStmt{Call: call.(*goast.CallExpr)}}
		}
		return []goast.Stmt{&goast.DeferStmt{Call: call.(*goast.CallExpr)}}
	case *ast.SendStmt:
		return []goast.Stmt{&goast.SendStmt{Chan: paren(l.expr(s.Chan)), Value: l.expr(s.Value)}}
	case *ast.SelectStmt:
		sel := &goast.SelectStmt{Body: &goast.BlockStmt{}}
		for _, c := range s.Cases {
			cc := &goast.CommClause{Body: l.block(c.Body).List}
			if c.Comm != nil {
				if !isComm(c.Comm) {
					l.errorf(c.Comm, "a select case must send (ch <- v) or receive (<-ch)")
				}
				cc.Comm = l.stmt(c.Comm)[0]
			}
			sel.Body.List = append(sel.Body.List, cc)
		}
		return []goast.Stmt{sel}
	case *ast.LabeledStmt:
		// The label goes on the first Go statement; pass gives none.
		stmts := l.stmt(s.Stmt)
		if len(stmts) == 0 {
			stmts = []goast.Stmt{&goast.EmptyStmt{Implicit: true}}
		}
		stmts[0] = &goast.LabeledStmt{Label: id(s.Label.Name), Stmt: stmts[0]}
		return stmts
	case *ast.VarDecl, *ast.ConstDecl:
		return []goast.Stmt{&goast.DeclStmt{Decl: l.valueDecl(s)}}
	case *ast.TypeDecl:
		return []goast.Stmt{&goast.DeclStmt{Decl: l.typeDecl(s)}}
	}
	l.errorf(s, "%s is not supported yet", nodeName(s))
	return nil
}

// isComm reports whether s can be a select case: ch <- v, <-ch, or an
// assignment from <-ch.
func isComm(s ast.Stmt) bool {
	recv := func(x ast.Expr) bool {
		u, ok := x.(*ast.UnaryExpr)
		return ok && u.Op == "<-"
	}
	switch s := s.(type) {
	case *ast.SendStmt:
		return true
	case *ast.ExprStmt:
		return recv(s.X)
	case *ast.AssignStmt:
		return len(s.Rhs) == 1 && recv(s.Rhs[0]) && (s.Op == ":=" || s.Op == "=")
	}
	return false
}

// typeSwitch lowers switch type(x) as v to switch v := x.(type).
func (l *lowerer) typeSwitch(s *ast.SwitchStmt) goast.Stmt {
	var assign goast.Stmt = &goast.ExprStmt{X: &goast.TypeAssertExpr{X: paren(l.expr(s.Subject))}}
	if s.Bind != nil {
		assign = &goast.AssignStmt{Lhs: []goast.Expr{id(s.Bind.Name)}, Tok: token.DEFINE, Rhs: []goast.Expr{assign.(*goast.ExprStmt).X}}
	}
	sw := &goast.TypeSwitchStmt{Assign: assign, Body: &goast.BlockStmt{}}
	for _, c := range s.Cases {
		var types []goast.Expr
		for _, v := range c.Values {
			types = append(types, l.typ(v))
		}
		sw.Body.List = append(sw.Body.List, &goast.CaseClause{List: types, Body: l.block(c.Body).List})
	}
	return sw
}

// ifStmt lowers if/elif/else. An elif becomes else if.
func (l *lowerer) ifStmt(s *ast.IfStmt) *goast.IfStmt {
	g := &goast.IfStmt{}
	if f, ok := s.Cond.(*ast.FailsExpr); ok {
		g.Init, g.Cond = l.failsCond(f)
	} else {
		g.Cond = l.expr(s.Cond)
	}
	g.Body = l.block(s.Body)
	if len(s.Else) == 1 {
		if elif, ok := s.Else[0].(*ast.IfStmt); ok {
			g.Else = l.ifStmt(elif)
			return g
		}
	}
	if s.Else != nil {
		g.Else = l.block(s.Else)
	}
	return g
}

// forStmt lowers the loops that do not need type information: range(n),
// range(a, b), enumerate(xs) and m.items().
func (l *lowerer) forStmt(s *ast.ForStmt) goast.Stmt {
	body := l.block(s.Body)
	t0 := id(s.Targets[0].Name)
	if call, ok := s.Iter.(*ast.CallExpr); ok {
		fn, _ := call.Fun.(*ast.Ident)
		sel, _ := call.Fun.(*ast.SelectorExpr)
		nt, na := len(s.Targets), len(call.Args)
		switch {
		case fn != nil && fn.Name == "range" && nt == 1 && na == 1:
			r := &goast.RangeStmt{Key: t0, Tok: token.DEFINE, X: l.expr(call.Args[0]), Body: body}
			if t0.Name == "_" {
				r.Key, r.Tok = nil, token.ILLEGAL
			}
			return r
		case fn != nil && fn.Name == "range" && nt == 1 && na == 2:
			// shortcut: the end is evaluated on each iteration, not once; evaluate it once if a caller depends on that.
			return &goast.ForStmt{
				Init: &goast.AssignStmt{Lhs: []goast.Expr{t0}, Tok: token.DEFINE, Rhs: []goast.Expr{l.expr(call.Args[0])}},
				Cond: &goast.BinaryExpr{X: t0, Op: token.LSS, Y: paren(l.expr(call.Args[1]))},
				Post: &goast.IncDecStmt{X: t0, Tok: token.INC},
				Body: body,
			}
		case fn != nil && fn.Name == "range" && nt == 1 && na == 3:
			return l.rangeStep(call, t0, body)
		case fn != nil && fn.Name == "enumerate" && nt == 2 && na == 1:
			return &goast.RangeStmt{Key: t0, Value: id(s.Targets[1].Name), Tok: token.DEFINE, X: l.expr(call.Args[0]), Body: body}
		case sel != nil && sel.Sel.Name == "items" && nt == 2 && na == 0:
			return &goast.RangeStmt{Key: t0, Value: id(s.Targets[1].Name), Tok: token.DEFINE, X: l.expr(sel.X), Body: body}
		}
	}
	if len(s.Targets) == 2 {
		l.errorf(s, "a for loop over a slice or dict has one target; use enumerate(...) or .items() for two")
	}
	if t0.Name == "_" {
		return &goast.RangeStmt{X: l.expr(s.Iter), Body: body}
	}
	// Pass 2 picks key or value from the type of the iterated value: for
	// x in xs gives the elements of a slice but the keys of a dict.
	return &goast.RangeStmt{Key: id("_"), Value: t0, Tok: token.DEFINE, X: placeholder("__pun_iter", l.expr(s.Iter)), Body: body}
}

// rangeStep lowers range(a, b, step). The step must be a non-zero integer
// constant, so its sign picks the comparison: i < b counts up, i > b down.
func (l *lowerer) rangeStep(call *ast.CallExpr, t0 *goast.Ident, body *goast.BlockStmt) goast.Stmt {
	step := call.Args[2]
	neg := false
	if u, ok := step.(*ast.UnaryExpr); ok && u.Op == "-" {
		neg, step = true, u.X
	}
	lit, ok := step.(*ast.BasicLit)
	if !ok || lit.Kind != lexer.Int {
		l.errorf(call.Args[2], "the step of range must be an integer constant, such as 2 or -1")
	}
	if n, err := strconv.ParseInt(strings.ReplaceAll(lit.Value, "_", ""), 0, 64); err == nil && n == 0 {
		l.errorf(call.Args[2], "the step of range cannot be 0")
	}
	cmp, post := token.LSS, token.ADD_ASSIGN
	if neg {
		cmp, post = token.GTR, token.SUB_ASSIGN
	}
	return &goast.ForStmt{
		Init: &goast.AssignStmt{Lhs: []goast.Expr{t0}, Tok: token.DEFINE, Rhs: []goast.Expr{l.expr(call.Args[0])}},
		Cond: &goast.BinaryExpr{X: t0, Op: cmp, Y: paren(l.expr(call.Args[1]))},
		Post: &goast.AssignStmt{Lhs: []goast.Expr{t0}, Tok: post, Rhs: []goast.Expr{&goast.BasicLit{Kind: token.INT, Value: lit.Value}}},
		Body: body,
	}
}

func (l *lowerer) exprs(xs []ast.Expr) []goast.Expr {
	var out []goast.Expr
	for _, x := range xs {
		out = append(out, l.expr(x))
	}
	return out
}

// paren wraps operators in parentheses. The Pun tree already has the right
// grouping, and go/printer does not add parentheses itself.
func paren(x goast.Expr) goast.Expr {
	switch x.(type) {
	case *goast.BinaryExpr, *goast.UnaryExpr:
		return &goast.ParenExpr{X: x}
	}
	return x
}

func (l *lowerer) expr(x ast.Expr) goast.Expr {
	switch x := x.(type) {
	case *ast.Ident:
		if x.Name == "str" {
			return id("string") // a conversion: str(x)
		}
		if x.Name == "char" {
			return id("rune") // a conversion: char(x)
		}
		if l.isEmpty(x) {
			return emptyStruct() // a type used as a value
		}
		return id(x.Name)
	case *ast.BasicLit:
		switch x.Kind {
		case lexer.Int:
			return &goast.BasicLit{Kind: token.INT, Value: x.Value}
		case lexer.Float:
			return &goast.BasicLit{Kind: token.FLOAT, Value: x.Value}
		case lexer.Char:
			return &goast.BasicLit{Kind: token.CHAR, Value: x.Value} // Go's rune syntax
		case lexer.String:
			return &goast.BasicLit{Kind: token.STRING, Value: strconv.Quote(l.str(x, x.Value))}
		}
	case *ast.FString:
		return l.fstring(x)
	case *ast.UnaryExpr:
		switch x.Op {
		case "ref":
			return &goast.UnaryExpr{Op: token.AND, X: paren(l.expr(x.X))}
		case "deref":
			return &goast.StarExpr{X: paren(l.expr(x.X))}
		}
		return &goast.UnaryExpr{Op: goTokens[x.Op], X: paren(l.expr(x.X))}
	case *ast.BinaryExpr:
		if x.Op == "in" {
			return placeholder(inMark, l.expr(x.X), l.expr(x.Y))
		}
		if x.Op == "not in" {
			return &goast.UnaryExpr{Op: token.NOT, X: placeholder(inMark, l.expr(x.X), l.expr(x.Y))}
		}
		return &goast.BinaryExpr{X: paren(l.expr(x.X)), Op: goTokens[x.Op], Y: paren(l.expr(x.Y))}
	case *ast.SelectorExpr:
		if m := l.enumMember(x); m != nil {
			return m
		}
		return &goast.SelectorExpr{X: paren(l.expr(x.X)), Sel: id(x.Sel.Name)}
	case *ast.IndexExpr:
		if t := l.compositeType(x); t != nil {
			return t // a type used as a value: make(slice[int], n)
		}
		if len(x.Indices) == 1 {
			return &goast.IndexExpr{X: paren(l.expr(x.X)), Index: l.expr(x.Indices[0])}
		}
		return &goast.IndexListExpr{X: paren(l.expr(x.X)), Indices: l.exprs(x.Indices)}
	case *ast.SliceExpr:
		s := &goast.SliceExpr{X: paren(l.expr(x.X)), Slice3: x.Cap != nil}
		s.Low, s.High, s.Max = l.optExpr(x.Lo), l.optExpr(x.Hi), l.optExpr(x.Cap)
		return s
	case *ast.CallExpr:
		return l.call(x)
	case *ast.TypeAssertExpr:
		if x.OK {
			l.errorf(x, "as? needs two targets: v, ok := x as? T")
		}
		return &goast.TypeAssertExpr{X: paren(l.expr(x.X)), Type: l.typ(x.Type)}
	case *ast.FuncLit:
		return &goast.FuncLit{Type: l.funcType(x.Sig), Body: l.funcBody(x.Sig, x.Body)}
	case *ast.TryExpr:
		l.errorf(x, "? is valid only on the outer call of a statement, or of the right side of := or =")
	case *ast.Lambda:
		return l.lambda(x)
	case *ast.ListComp:
		return l.listComp(x)
	case *ast.DictComp:
		return l.dictComp(x)
	case *ast.ListLit:
		// An empty literal gets its type from its target (target.go).
		return placeholder("__pun_slice", l.exprs(x.Elts)...)
	case *ast.SetLit:
		return l.setLit(x)
	case *ast.SetComp:
		return l.setComp(x)
	case *ast.DictLit:
		return placeholder("__pun_dict", placeholder("__pun_slice", l.exprs(x.Keys)...), placeholder("__pun_slice", l.exprs(x.Values)...))
	}
	l.errorf(x, "%s is not supported yet", nodeName(x))
	return nil
}

func (l *lowerer) optExpr(x ast.Expr) goast.Expr {
	if x == nil {
		return nil
	}
	return l.expr(x)
}

// structLit lowers a call to a struct literal: Point(X=1) is Point{X: 1}.
// It returns nil if c is not a struct literal: c has no keyword arguments
// and does not call a struct declared in the package.
func (l *lowerer) structLit(c *ast.CallExpr) goast.Expr {
	keywords := 0
	for _, a := range c.Args {
		if _, ok := a.(*ast.KeywordArg); ok {
			keywords++
		}
	}
	fun := c.Fun
	if ix, ok := fun.(*ast.IndexExpr); ok {
		fun = ix.X // a generic struct: Stack[int]()
	}
	if fn, ok := fun.(*ast.Ident); keywords == 0 && !(ok && l.structs[fn.Name]) && !(len(c.Args) == 0 && l.goStruct(fun)) {
		return nil
	}
	lit := &goast.CompositeLit{Type: l.typ(c.Fun)}
	for _, a := range c.Args {
		switch a := a.(type) {
		case *ast.KeywordArg:
			lit.Elts = append(lit.Elts, &goast.KeyValueExpr{Key: id(a.Name.Name), Value: l.expr(a.Value)})
		case *ast.StarExpr:
			l.errorf(a, "a struct literal cannot have a *spread argument")
		default:
			if keywords > 0 {
				l.errorf(a, "a struct literal cannot mix keyword and positional arguments")
			}
			lit.Elts = append(lit.Elts, l.expr(a))
		}
	}
	return lit
}

func (l *lowerer) call(c *ast.CallExpr) goast.Expr {
	if l.isEmpty(c.Fun) {
		if len(c.Args) > 0 {
			l.errorf(c, "Empty() takes no arguments")
		}
		return &goast.CompositeLit{Type: emptyStruct()} // struct{}{}
	}
	// pkg.T.values() of a Go type is a slice literal, not a call.
	if sel, ok := c.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "values" && len(c.Args) == 0 {
		if lit, ok := l.enumMember(sel).(*goast.CompositeLit); ok {
			return lit
		}
	}
	if t := l.compositeType(c.Fun); t != nil {
		switch _, isChan := t.(*goast.ChanType); {
		case isChan && len(c.Args) == 0:
			l.errorf(c, "make a channel with make(%s, size)", "Channel[T]")
		case len(c.Args) == 0:
			return &goast.CompositeLit{Type: t}
		case len(c.Args) == 1 && isLit(c.Args[0]):
			return l.lit(c.Args[0], t, false)
		case len(c.Args) == 1 && isSetType(c.Fun):
			l.errorf(c, "make a set from values with set(xs)")
		case len(c.Args) == 1:
			return &goast.CallExpr{Fun: t, Args: []goast.Expr{l.expr(c.Args[0])}} // a conversion
		}
		l.errorf(c, "a slice, dict or array type takes at most one argument")
	}
	if lit := l.structLit(c); lit != nil {
		return lit
	}
	// (ref T)(x) converts to a pointer type: a pointer cannot be called.
	if u, ok := c.Fun.(*ast.UnaryExpr); ok && u.Op == "ref" && len(c.Args) == 1 {
		return &goast.CallExpr{Fun: &goast.ParenExpr{X: l.typ(u)}, Args: []goast.Expr{l.expr(c.Args[0])}}
	}
	fn, _ := c.Fun.(*ast.Ident)
	if fn != nil && fn.Name == "sleep" {
		return l.sleep(c)
	}
	if fn != nil && fn.Name == "array" {
		return l.array(c)
	}
	if fn != nil && fn.Name == "set" {
		return l.toSet(c)
	}
	g := &goast.CallExpr{Fun: paren(l.expr(c.Fun))}
	if fn != nil && fn.Name == "print" {
		g.Fun = &goast.SelectorExpr{X: id(l.pkg("fmt")), Sel: id("Println")}
	}
	for i, a := range c.Args {
		switch a := a.(type) {
		case *ast.StarExpr:
			if i != len(c.Args)-1 {
				l.errorf(a, "a *spread argument must be the last argument")
			}
			g.Ellipsis = 1 // any valid position makes the printer write "..."
			g.Args = append(g.Args, l.expr(a.X))
		default:
			g.Args = append(g.Args, l.expr(a))
		}
	}
	return g
}

// compositeType returns the Go type of fun if it is slice[T], dict[K, V] or
// array[T, N], and nil otherwise.
func (l *lowerer) compositeType(fun ast.Expr) goast.Expr {
	if ix, ok := fun.(*ast.IndexExpr); ok {
		if base, ok := ix.X.(*ast.Ident); ok && (base.Name == "slice" || base.Name == "dict" || base.Name == "array" || base.Name == "set" || chanDirs[base.Name] != 0) {
			return l.typ(fun)
		}
	}
	return nil
}

// emptyLitNeedsType reports an error if x is an empty slice or dict literal.
func (l *lowerer) emptyLitNeedsType(x ast.Expr) {
	switch x := x.(type) {
	case *ast.ListLit:
		if len(x.Elts) == 0 {
			l.errorf(x, "an empty slice needs a type, for example slice[int]()")
		}
	case *ast.DictLit:
		if len(x.Keys) == 0 {
			l.errorf(x, "an empty dict needs a type, for example dict[str, int]()")
		}
	}
}

// array lowers array([1, 2, 3]), an array whose length is the number of
// elements. targets writes it as [...]int{1, 2, 3} once the element type
// is known.
func (l *lowerer) array(c *ast.CallExpr) goast.Expr {
	if len(c.Args) == 1 {
		if list, ok := c.Args[0].(*ast.ListLit); ok && len(list.Elts) > 0 {
			return placeholder(arrayMark, placeholder("__pun_slice", l.exprs(list.Elts)...))
		}
	}
	l.errorf(c, "array takes a slice literal with elements, for example array([1, 2, 3])")
	return nil
}

func isLit(x ast.Expr) bool {
	switch x.(type) {
	case *ast.ListLit, *ast.DictLit, *ast.SetLit:
		return true
	}
	return false
}

// lit lowers a slice or dict literal to a Go composite literal of type t.
// A nested literal whose element type is a slice, dict or array type leaves
// out its type, as Go allows: slice[slice[int]]([[1]]) is [][]int{{1}}. Other
// nested literals get their type from their elements: in slice[any]([[1]]),
// the [1] is []int{1}. elide leaves out the type of the literal itself.
func (l *lowerer) lit(x ast.Expr, t goast.Expr, elide bool) goast.Expr {
	var keyType, eltType goast.Expr
	switch t := t.(type) {
	case *goast.ArrayType:
		eltType = t.Elt
	case *goast.MapType:
		keyType, eltType = t.Key, t.Value
	}
	elt := func(e ast.Expr, et goast.Expr) goast.Expr {
		switch et.(type) {
		case *goast.ArrayType, *goast.MapType:
			if isLit(e) {
				return l.lit(e, et, true)
			}
		}
		return l.expr(e)
	}
	cl := &goast.CompositeLit{Type: t}
	if elide {
		cl.Type = nil
	}
	switch x := x.(type) {
	case *ast.ListLit:
		for _, e := range x.Elts {
			cl.Elts = append(cl.Elts, elt(e, eltType))
		}
	case *ast.DictLit:
		for i := range x.Keys {
			cl.Elts = append(cl.Elts, &goast.KeyValueExpr{Key: elt(x.Keys[i], keyType), Value: elt(x.Values[i], eltType)})
		}
	case *ast.SetLit:
		for _, e := range x.Elts {
			cl.Elts = append(cl.Elts, &goast.KeyValueExpr{Key: elt(e, keyType), Value: emptyValue()})
		}
	}
	return cl
}

// nodeName names a node kind in errors, for example "ListComp".
func nodeName(n ast.Node) string {
	return strings.TrimPrefix(fmt.Sprintf("%T", n), "*ast.")
}

// sleep lowers sleep(seconds) to time.Sleep. sleep(2) is
// time.Sleep(2 * time.Second); other values convert through float64, so
// sleep(0.5) waits half a second.
func (l *lowerer) sleep(c *ast.CallExpr) goast.Expr {
	if len(c.Args) != 1 {
		l.errorf(c, "sleep takes one argument: the number of seconds")
	}
	if _, kw := c.Args[0].(*ast.KeywordArg); kw {
		l.errorf(c, "sleep takes one argument: the number of seconds")
	}
	time := l.pkg("time")
	second := &goast.SelectorExpr{X: id(time), Sel: id("Second")}
	var d goast.Expr
	if lit, ok := c.Args[0].(*ast.BasicLit); ok && lit.Kind == lexer.Int {
		d = &goast.BinaryExpr{X: l.expr(lit), Op: token.MUL, Y: second}
	} else {
		seconds := l.expr(c.Args[0])
		if !ok || lit.Kind != lexer.Float {
			seconds = &goast.CallExpr{Fun: id("float64"), Args: []goast.Expr{seconds}}
		}
		nanos := &goast.BinaryExpr{X: seconds, Op: token.MUL, Y: &goast.CallExpr{Fun: id("float64"), Args: []goast.Expr{second}}}
		d = &goast.CallExpr{Fun: &goast.SelectorExpr{X: id(time), Sel: id("Duration")}, Args: []goast.Expr{nanos}}
	}
	return &goast.CallExpr{Fun: &goast.SelectorExpr{X: id(time), Sel: id("Sleep")}, Args: []goast.Expr{d}}
}
