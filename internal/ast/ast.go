// Package ast declares the syntax tree of Pun source files. See docs/grammar.md.
//
// Types are expressions, as in go/ast: slice[int] is an IndexExpr and
// fmt.Stringer is a SelectorExpr.
package ast

import "github.com/orkhan-huseyn/pun/internal/lexer"

// Pos is a source position. Line and Col are 1-based.
type Pos struct{ Line, Col int }

// Position returns p. Every node embeds a Pos.
func (p Pos) Position() Pos { return p }

// Node is any syntax tree node.
type Node interface{ Position() Pos }

// Expr is an expression or a type.
type Expr interface {
	Node
	exprNode()
}

// Stmt is a statement.
type Stmt interface {
	Node
	stmtNode()
}

// Decl is a top-level declaration.
type Decl interface {
	Node
	declNode()
}

// Expressions and types.
type (
	// Ident is a name. true, false and nil are also Idents.
	Ident struct {
		Pos
		Name string
	}

	// BasicLit is a number, string or char literal. Value is the source text.
	BasicLit struct {
		Pos
		Kind  lexer.Kind // Int, Float, String or Char
		Value string
	}

	// FString is f"..." (a string) or e"..." (an error). Text holds the
	// literal pieces as Go string bodies, with escapes not yet decoded;
	// Text[i] comes before Values[i]. Specs[i] is the fmt verb of
	// Values[i] without %, or "" for %v.
	FString struct {
		Pos
		Error  bool
		Text   []string // len(Values) + 1 pieces
		Values []Expr
		Specs  []string
	}

	// UnaryExpr is -x, +x, ^x, not x, ref x or deref x. As a type, ref T is
	// also a UnaryExpr.
	UnaryExpr struct {
		Pos
		Op string
		X  Expr
	}

	// BinaryExpr is x Op y. Op is the operator text. "not in" and "is not"
	// have one space. Pos is the position of the operator.
	BinaryExpr struct {
		Pos
		Op   string
		X, Y Expr
	}

	// NamedExpr is (name := value).
	NamedExpr struct {
		Pos
		Name  *Ident
		Value Expr
	}

	// SelectorExpr is x.Sel.
	SelectorExpr struct {
		Pos
		X   Expr
		Sel *Ident
	}

	// IndexExpr is x[i], or x[T1, T2] with type arguments.
	IndexExpr struct {
		Pos
		X       Expr
		Indices []Expr
	}

	// SliceExpr is x[Lo:Hi, cap=Cap]. Omitted parts are nil.
	SliceExpr struct {
		Pos
		X, Lo, Hi, Cap Expr
	}

	// CallExpr is Fun(Args). An argument can be a KeywordArg or a StarExpr.
	CallExpr struct {
		Pos
		Fun  Expr
		Args []Expr
	}

	// KeywordArg is Name=Value in a call. Only struct literals accept it.
	KeywordArg struct {
		Pos
		Name  *Ident
		Value Expr
	}

	// TypeAssertExpr is X as Type, or X as? Type when OK is true.
	TypeAssertExpr struct {
		Pos
		X, Type Expr
		OK      bool
	}

	// TryExpr is Call? or Call? Err. Err is the error to return instead of
	// the error of the call, or nil.
	TryExpr struct {
		Pos
		Call *CallExpr
		Err  Expr
	}

	// FailsExpr is Call fails as Name, the whole condition of an if or elif.
	// Name can be nil.
	FailsExpr struct {
		Pos
		Call *CallExpr
		Name *Ident
	}

	// StarExpr is *X: a spread argument, or a variadic parameter type.
	StarExpr struct {
		Pos
		X Expr
	}

	// ListLit is [a, b].
	ListLit struct {
		Pos
		Elts []Expr
	}

	// DictLit is {k: v}. Keys and Values have the same length.
	DictLit struct {
		Pos
		Keys, Values []Expr
	}

	// SetLit is {a, b}.
	SetLit struct {
		Pos
		Elts []Expr
	}

	// ListComp is [Elt for ... if ...].
	ListComp struct {
		Pos
		Elt     Expr
		Clauses []*Comp
	}

	// DictComp is {Key: Value for ... if ...}.
	DictComp struct {
		Pos
		Key, Value Expr
		Clauses    []*Comp
	}

	// SetComp is {Elt for ... if ...}.
	SetComp struct {
		Pos
		Elt     Expr
		Clauses []*Comp
	}

	// Lambda is params -> Body, or params -> followed by an indented Block.
	// Exactly one of Body and Block is set.
	Lambda struct {
		Pos
		Params []*Param
		Body   Expr
		Block  []Stmt
	}

	// FuncLit is a function literal with a block.
	FuncLit struct {
		Pos
		Sig  *Signature
		Body []Stmt
	}

	// FuncType is func(T1, *T2) -> R. A variadic parameter is a StarExpr.
	FuncType struct {
		Pos
		Params  []Expr
		Results []Expr
	}
)

// Comp is a comprehension clause: "for Targets in X", or "if X" when
// Targets is nil.
type Comp struct {
	Pos
	Targets []*Ident
	X       Expr
}

// Param is a function or lambda parameter. Type is nil for a lambda
// parameter without a type.
type Param struct {
	Pos
	Name     *Ident
	Type     Expr
	Variadic bool
}

// Signature is the parameters and results of a function.
type Signature struct {
	Params  []*Param
	Results []Expr
}

// Statements.
type (
	// ExprStmt is an expression used as a statement.
	ExprStmt struct {
		Pos
		X Expr
	}

	// AssignStmt is Lhs Op Rhs. Op is ":=", "=" or an augmented operator
	// such as "+=".
	AssignStmt struct {
		Pos
		Lhs []Expr
		Op  string
		Rhs []Expr
	}

	// ReturnStmt is return Results.
	ReturnStmt struct {
		Pos
		Results []Expr
	}

	// BranchStmt is break, continue, fallthrough or goto. Label is nil for
	// fallthrough and can be nil for break and continue.
	BranchStmt struct {
		Pos
		Tok   string
		Label *Ident
	}

	// PassStmt is pass.
	PassStmt struct{ Pos }

	// IfStmt is if/elif/else. An elif is an IfStmt as the only statement of
	// Else.
	IfStmt struct {
		Pos
		Cond Expr
		Body []Stmt
		Else []Stmt
	}

	// WhileStmt is while Cond.
	WhileStmt struct {
		Pos
		Cond Expr
		Body []Stmt
	}

	// ForStmt is for Targets in Iter.
	ForStmt struct {
		Pos
		Targets []*Ident
		Iter    Expr
		Body    []Stmt
	}

	// SwitchStmt is switch Subject. Subject is nil for a switch without a
	// subject. In a type switch, switch type(Subject) as Bind, the case
	// values are types and Bind can be nil.
	SwitchStmt struct {
		Pos
		Subject    Expr
		TypeSwitch bool
		Bind       *Ident
		Cases      []*CaseClause
	}

	// CallStmt is go Call or defer Call; Tok is "go" or "defer". Call is a
	// CallExpr, or a FuncLit, which is called with no arguments.
	CallStmt struct {
		Pos
		Tok  string
		Call Expr
	}

	// SendStmt is Chan <- Value.
	SendStmt struct {
		Pos
		Chan, Value Expr
	}

	// SelectStmt is select: with communication cases.
	SelectStmt struct {
		Pos
		Cases []*CommClause
	}

	// LabeledStmt is Label: Stmt.
	LabeledStmt struct {
		Pos
		Label *Ident
		Stmt  Stmt
	}
)

// CaseClause is one case of a switch. Values is nil for default.
type CaseClause struct {
	Pos
	Values []Expr
	Body   []Stmt
}

// CommClause is one case of a select: a send, a receive or an assignment
// from a receive. Comm is nil for default.
type CommClause struct {
	Pos
	Comm Stmt
	Body []Stmt
}

// Declarations. VarDecl and ConstDecl are also statements.
type (
	// VarDecl is var Names: Type = Value. Type or Value can be nil. Only a
	// VarDecl with one name has a Value.
	VarDecl struct {
		Pos
		Names []*Ident
		Type  Expr
		Value Expr
	}

	// ConstDecl is const Name: Type = Value. Type can be nil.
	ConstDecl struct {
		Pos
		Name  *Ident
		Type  Expr
		Value Expr
	}

	// FuncDecl is a top-level function, or a method when Recv is not nil.
	FuncDecl struct {
		Pos
		Recv       *Param
		Name       *Ident
		TypeParams []*TypeParam
		Sig        *Signature
		Body       []Stmt
	}

	// TypeDecl is type Name Type, or type Name = Type when Alias is true.
	TypeDecl struct {
		Pos
		Name       *Ident
		TypeParams []*TypeParam
		Alias      bool
		Type       Expr
	}

	// InterfaceDecl is interface Name(Embeds): Methods. The methods have no
	// Body. Types are the type set lines, such as int | ~float64.
	InterfaceDecl struct {
		Pos
		Name       *Ident
		TypeParams []*TypeParam
		Embeds     []Expr
		Methods    []*FuncDecl
		Types      []Expr
	}

	// EnumDecl is enum Name(Base): Members. Base can be nil.
	EnumDecl struct {
		Pos
		Name    *Ident
		Base    Expr
		Members []*EnumMember
	}

	// StructDecl is struct Name(Embeds): Fields.
	StructDecl struct {
		Pos
		Name       *Ident
		TypeParams []*TypeParam
		Embeds     []Expr
		Fields     []*Field
	}
)

// TypeParam is Name: Constraint in [T: cmp.Ordered]. Constraint is nil for
// any. A constraint can be a union such as int | ~float64: a BinaryExpr with
// Op "|" and UnaryExprs with Op "~".
type TypeParam struct {
	Pos
	Name       *Ident
	Constraint Expr
}

// EnumMember is Name = Value in an enum. Value can be nil.
type EnumMember struct {
	Pos
	Name  *Ident
	Value Expr
}

// Field is a struct field. Tags are the key="value" pairs of @tag(...).
type Field struct {
	Pos
	Name *Ident
	Type Expr
	Tags []*KeywordArg
}

// Import is "import Path as Alias", or "from Path import Names" when Names
// is not nil. Path is the Go import path, for example "net/http".
type Import struct {
	Pos
	Path  string
	Alias *Ident
	Names []*ImportName
}

// ImportName is Name as Alias in a from-import. Alias can be nil.
type ImportName struct {
	Pos
	Name, Alias *Ident
}

// File is a source file.
type File struct {
	Imports []*Import
	Decls   []Decl
}

func (*Ident) exprNode()          {}
func (*BasicLit) exprNode()       {}
func (*FString) exprNode()        {}
func (*UnaryExpr) exprNode()      {}
func (*BinaryExpr) exprNode()     {}
func (*NamedExpr) exprNode()      {}
func (*SelectorExpr) exprNode()   {}
func (*IndexExpr) exprNode()      {}
func (*SliceExpr) exprNode()      {}
func (*CallExpr) exprNode()       {}
func (*KeywordArg) exprNode()     {}
func (*StarExpr) exprNode()       {}
func (*TryExpr) exprNode()        {}
func (*FailsExpr) exprNode()      {}
func (*TypeAssertExpr) exprNode() {}
func (*ListLit) exprNode()        {}
func (*DictLit) exprNode()        {}
func (*ListComp) exprNode()       {}
func (*DictComp) exprNode()       {}
func (*SetLit) exprNode()         {}
func (*SetComp) exprNode()        {}
func (*Lambda) exprNode()         {}
func (*FuncLit) exprNode()        {}
func (*FuncType) exprNode()       {}

func (*ExprStmt) stmtNode()    {}
func (*AssignStmt) stmtNode()  {}
func (*ReturnStmt) stmtNode()  {}
func (*BranchStmt) stmtNode()  {}
func (*PassStmt) stmtNode()    {}
func (*IfStmt) stmtNode()      {}
func (*WhileStmt) stmtNode()   {}
func (*ForStmt) stmtNode()     {}
func (*SwitchStmt) stmtNode()  {}
func (*LabeledStmt) stmtNode() {}
func (*CallStmt) stmtNode()    {}
func (*SendStmt) stmtNode()    {}
func (*SelectStmt) stmtNode()  {}
func (*VarDecl) stmtNode()     {}
func (*ConstDecl) stmtNode()   {}
func (*TypeDecl) stmtNode()    {}

func (*VarDecl) declNode()       {}
func (*ConstDecl) declNode()     {}
func (*FuncDecl) declNode()      {}
func (*StructDecl) declNode()    {}
func (*TypeDecl) declNode()      {}
func (*InterfaceDecl) declNode() {}
func (*EnumDecl) declNode()      {}
