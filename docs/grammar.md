# Pun grammar (Phase 1)

This document defines the syntax that the Phase 1 lexer and parser accept.

**Notation.** EBNF as in the Go specification: `|` alternation, `()` grouping,
`[]` option (0 or 1), `{}` repetition (0 or more). `lower_case` names are
tokens from the lexer. `CamelCase` names are productions. Text in quotes is a
literal keyword or operator.

**Scope.** Imports, functions, variables, constants, control flow, structs,
methods, `ref`/`deref`, slices, dicts, closures, interfaces, generics, enums,
type switches and assertions, channels, `go`, `defer`, `select`, `goto`,
`fallthrough`, f-strings, e-strings, lambdas and comprehensions. Later phases add tuple values and decorators.

---

## 1. Lexical structure

### 1.1 Source text
- Source is UTF-8.
- A comment starts with `#` and ends at the end of the line.

### 1.2 Lines and indentation
- The lexer makes a `newline` token at the end of each logical line.
- Indentation uses spaces only. A tab in indentation is an error. `pun fmt`
  uses 4 spaces.
- The lexer keeps a stack of indentation widths. When a line is more indented
  than the top of the stack, the lexer makes an `indent` token. When a line is
  less indented, it makes one `dedent` token for each width it pops. The new
  width must be on the stack, or the lexer shows an error.
- Blank lines and lines that contain only a comment make no tokens.
- There is no backslash line continuation. Use brackets.
- At the end of the file, the lexer makes `newline` (if needed), then a
  `dedent` for each open indentation level, then `eof`.

### 1.3 Brackets and the closure block rule
Inside `(`, `[` or `{`, a line break makes no tokens. Indentation is not
significant there.

Exception: **the closure block rule.** A function literal or a lambda can
have a block inside brackets:

```
http.HandleFunc("/", func(w: http.ResponseWriter, r: ref http.Request):
    fmt.Fprintln(w, "hi")
)
```

The lexer keeps a stack of modes. Each mode is *block* or *bracket*. The file
starts in block mode.

1. An opening bracket pushes a bracket mode. The matching closing bracket pops
   it.
2. In bracket mode, a `:` or `->` that is the last token on its line (a
   comment can follow it) pushes a new block mode. The *base width* of the new
   mode is the indentation of the line that contains the `:` or `->`. The lexer makes `newline`.
   The next non-blank line must be indented more than the base width. The
   lexer makes `indent` for it.
3. In this block mode, the lexer makes `newline`, `indent` and `dedent` as in
   §1.2.
4. When a line has an indentation equal to or less than the base width, the
   lexer makes `newline`, then `dedent` tokens to close all open levels of
   this block mode, then pops the mode. The tokens on that line continue in
   the bracket mode.

Thus, inside brackets, a `:` at the end of a line always starts a block. A
dict literal must put each value on the same line as its key:
`{"a": 1}`, not `{"a":` followed by `1` on the next line.

Tokens for the example above:

```
ident . ident ( string , func ( ident : ... ) : newline
indent ident . ident ( ident , string ) newline dedent )
```

### 1.4 Identifiers
Same as Go: a letter or `_`, then letters, digits and `_`. Letters are Unicode
letters.

### 1.5 Keywords

```
and       as        break     case      const     continue  default
defer     deref     elif      else      enum      fallthrough for
from      func      go        goto      if        import    in
interface is        not       or        pass      ref       return
select    struct    switch    var       while     true      false
nil
```

`enum` declares an enum (§3). Built-in names such as `print`, `len`, `range`,
`slice`, `dict`, `set`, `str`, `char` and `cap` are identifiers, not keywords.

### 1.6 Operators and punctuation

```
+    -    *    /    %    &    |    ^    <<   >>   &^
+=   -=   *=   /=   %=   &=   |=   ^=   <<=  >>=  &^=
==   !=   <    <=   >    >=   =    :=   ->   <-   @
(    )    [    ]    {    }    ,    :    .    ?    ~
```

`?` appears only in `as?`, and `~` only in type sets (§3).
`<-` sends to and receives from a channel (§5, §6). The lexer uses the longest match. For example,
`<<=` is one token.

### 1.7 Literals
- **Integers:** Go syntax. Decimal, `0x`, `0o` and `0b`, with `_` between
  digits. A decimal integer cannot start with `0` (except `0` itself).
- **Floats:** Go syntax, including hexadecimal floats. There are no imaginary
  literals in Phase 1.
- **Strings:** as in Go. `"..."` is on one line and has Go escape sequences.
  `` `...` `` is a raw string that can span lines. There are no `r"..."` or
  triple-quoted strings.
- **Chars:** `'a'`, `'\n'`, `'é'`. A char literal holds one character and has
  the syntax of a Go rune literal. Its type is `char`, Go's `rune`.
- **f-strings:** `f"..."` builds a string. `{Expression}` puts in a value
  (`%v`). `{Expression:spec}` gives a Go fmt verb without `%`, for example
  `{x:.2f}` or `{n:d}`. `{{` and `}}` are literal braces. The expression
  cannot contain `"`. `f"{x} and {y:.2f}"` is
  `fmt.Sprintf("%v and %.2f", x, y)`.
- **e-strings:** `e"..."` builds an error, with the same rules. A value
  whose type is `error` gets `%w`, so it is wrapped: `e"load {path}: {err}"`
  is `fmt.Errorf("load %v: %w", path, err)`. Without values, `e"..."` is
  `errors.New("...")`.

---

## 2. Source files and imports

```ebnf
SourceFile   = { newline } { ImportDecl } { TopLevelDecl } eof .

ImportDecl   = "import" ImportSpec { "," ImportSpec } newline
             | "from" ImportPath "import" ImportNames newline .
ImportSpec   = ImportPath [ "as" identifier ] .
ImportPath   = DottedName | string_lit .
DottedName   = identifier { "." identifier } .
ImportNames  = ImportName { "," ImportName }
             | "(" ImportName { "," ImportName } [ "," ] ")" .
ImportName   = identifier [ "as" identifier ] .

TopLevelDecl = FuncDecl | StructDecl | InterfaceDecl | EnumDecl | TypeDecl newline
             | VarDecl newline | ConstDecl newline .
```

- `import net.http` imports the Go path `net/http` and binds `http`.
- `import "github.com/x/y" as y` imports any Go path.
- One line can list several paths: `import fmt, os, net.http as h`.
- All imports come before other declarations, as in Go.

### Packages and modules

- A package is a directory. All `.pun` and `.go` files in it are one
  package. A file has no `package` line: the package name is the directory
  name (with `-` and `.` changed to `_`), or `main` if a file declares
  `func main`.
- A module is a directory tree with a `pun.mod` file at its root. `pun.mod`
  has the syntax of Go's `go.mod`: `module`, `go`, `require` and the other
  directives. `pun.sum` is its `go.sum`.
- A package of the module is imported with its full path:
  `import "example.com/app/store" as store`. Packages cannot import each
  other in a cycle.
- `.go` files in a module are part of the build. A `.go` file in a Pun
  package belongs to that package, so generated code (for example protobuf)
  can stay in Go. Pun and Go packages of a module import each other freely.
- Requirements are Go modules. The build adds missing checksums and
  requirements to `pun.sum` and `pun.mod`, as `go build -mod=mod` does.
- Directories whose names start with `.` or `_`, and `testdata` directories,
  are not packages, as in Go.
- Tests are `_test.pun` and `_test.go` files. A `_test.pun` file is in the
  package that it tests, and declares `func TestX(t: ref testing.T):`.
  `pun test dir` runs the tests of a package and `pun test ./...` the tests
  of every package of the module; flags after the package go to `go test`.
  A failing test shows its `.pun` line.
- A `.pun` file outside a module is built alone and can import only the
  standard library.

---

## 3. Declarations

```ebnf
FuncDecl   = "func" [ Receiver ] identifier [ TypeParams ] Signature Block .
Receiver   = "(" identifier ":" Type ")" .
Signature  = Parameters [ "->" Result ] .
Parameters = "(" [ Param { "," Param } [ "," ] ] ")" .
Param      = identifier { "," identifier } ":" Type
           | "*" identifier ":" Type .
Result     = Type | "(" Type { "," Type } [ "," ] ")" .

StructDecl = "struct" identifier [ TypeParams ] [ "(" TypeName { "," TypeName } ")" ] ":"
             newline indent FieldDecl { FieldDecl } dedent .
FieldDecl  = IdentList ":" Type [ Tag ] newline
           | "pass" newline .
Tag        = "@" "tag" "(" TagPair { "," TagPair } [ "," ] ")" .
TagPair    = identifier "=" string_lit .

InterfaceDecl = "interface" identifier [ TypeParams ] [ "(" TypeName { "," TypeName } ")" ] ":"
             newline indent MethodSpec { MethodSpec } dedent .
MethodSpec = "func" identifier Signature newline
           | TypeSet newline
           | "pass" newline .
TypeDecl   = "type" identifier [ TypeParams ] [ "=" ] Type .
TypeParams = "[" TypeParam { "," TypeParam } [ "," ] "]" .
TypeParam  = identifier [ ":" TypeSet ] .
TypeSet    = TypeTerm { "|" TypeTerm } .
TypeTerm   = [ "~" ] Type .
EnumDecl   = "enum" identifier [ "(" Type ")" ] ":"
             newline indent EnumMember { EnumMember } dedent .
EnumMember = identifier [ "=" Expression ] newline .
IdentList  = identifier { "," identifier } .

VarDecl    = "var" IdentList ":" Type
           | "var" identifier ":" Type "=" Expression
           | "var" identifier "=" Expression .
ConstDecl  = "const" identifier [ ":" Type ] "=" Expression .
```

- A receiver makes a method: `func (r: Rect) Area() -> float64:`. With
  `ref`, the method has a pointer receiver: `func (r: ref Rect) Scale(f: float64):`.
- Names that share a type are listed once, as in Go: `func f(a, b: int)`,
  `X, Y: float64` in a struct and `var a, b: int`. A `var` with several names
  has no value; use `:=` for that. A field with `@tag` cannot be in a group.
- Only the last parameter can be variadic (`*xs: T`). It has its own type.
- `-> (int, error)` declares multiple results.
- The names in `struct Dog(Animal):` are embedded fields.
- `@tag` takes `key="value"` pairs and writes Go's tag:
  `Name: str @tag(json="name,omitempty", db="name")` is
  `` Name string `json:"name,omitempty" db:"name"` ``.
- An empty struct has one `pass` line.
- The names in `interface ReadCloser(Reader, Closer):` are embedded
  interfaces. An interface with no methods of its own has one `pass` line.
- `type Celsius float64` declares a new type and `type ID = str` an alias, as
  in Go. A `TypeDecl` is also a statement, for a local type.
- `enum Color:` declares the type `Color` and one constant per member. Pun
  has no `iota`: an enum replaces it. See *Enums* below.
- **Generics.** `func Max[T: cmp.Ordered](a: T, b: T) -> T:` declares a
  type parameter `T` with the constraint `cmp.Ordered`. `[T]` alone means
  `[T any]`. Structs, interfaces and `type` declarations take type parameters
  the same way: `struct Stack[T]:`. A method uses the type parameters of its
  receiver, `func (s: ref Stack[T]) Push(v: T):`, and cannot declare its own,
  as in Go.
- A constraint is a named type or a `TypeSet`, never an inline interface:
  Go's `[T interface{ String() string }]` is `[T: fmt.Stringer]`, or a named
  `interface` declared once. Pun prefers readable code to one-liners.
- A `TypeSet` line in an interface, such as `~int | ~float64`, limits the
  types that satisfy it, as in Go. `~T` means any type whose underlying type
  is `T`. `~` is valid only in a type set.
- `type` is not a keyword. It starts a declaration only when a name follows
  it, so `type(x)` is still a call.

### Enums

```
enum Color:
    Red
    Green
    Blue

enum HTTPStatus:
    OK = 200
    Created          # 201: one more than the member before
    NotFound = 404

enum Level(str):
    Debug = "debug"
    Info = "info"
```

- The base type is `int` unless the enum names one in parentheses. A base
  type other than an integer type needs a value on every member.
- In an integer enum, the first member is 0 and each member without a value is
  one more than the member before it.
- A member is used as `Color.Red`. It is the Go constant `Color_Red` of type
  `Color`, so Go code can use it too. This is the one place where the
  compiler makes a name; all other Pun names are the Go names.
- The compiler also makes a `String()` method that returns the member name
  (`"Red"`), and `Color.values()`, a slice of all members in declaration order.
- `switch` works on enums as on any other value. Values that are not members
  are allowed, as in Go: `Color(7)` is valid.

Lowering uses `iota`. A member with a value starts a new `const` block that
counts up from that value:

```go
type Color int

const (
	Color_Red Color = iota
	Color_Green
	Color_Blue
)

type HTTPStatus int

const (
	HTTPStatus_OK HTTPStatus = 200 + iota
	HTTPStatus_Created
)

const (
	HTTPStatus_NotFound HTTPStatus = 404 + iota
)

type Level string

const (
	Level_Debug Level = "debug"
	Level_Info  Level = "info"
)

func (c Color) String() string { ... } // "Red", "Green", "Blue", or "Color(7)"
```

#### Enums from Go packages

Go has no enums. It uses typed constants, usually with `iota`:
`time.Monday` is a constant of type `time.Weekday`. Pun treats these as
enums:

- The members of a Go type `T` are the exported constants of type `T` in
  the package that declares `T`. `time.Weekday.Monday` is `time.Monday`.
- A Go constant named `T_X`, as Pun makes them, is the member `X`. So
  `colors.Color.Red` works for an enum in another Pun package.
- `time.Weekday.values()` lists the members, sorted by value. Go export data
  does not keep the declaration order.
- The plain Go name still works: `time.Monday` is an ordinary constant. The
  enum form is the preferred one.
- The compiler makes no `String()` method for a Go type. It keeps the one the
  package has, if any.
- Untyped constants, such as `http.StatusOK`, are not enum members.

---

## 4. Types

```ebnf
Type      = TypeName [ TypeArgs ] | "ref" Type | FuncType | "(" Type ")" .
TypeName  = identifier [ "." identifier ] .
TypeArgs  = "[" TypeArg { "," TypeArg } [ "," ] "]" .
TypeArg   = Type | Expression .
FuncType  = "func" "(" [ ParamType { "," ParamType } [ "," ] ] ")" [ "->" Result ] .
ParamType = [ "*" ] Type .
```

- `Channel[T]` is the Go channel `chan T`. `SendChannel[T]` (`chan<- T`)
  can only send and `ReceiveChannel[T]` (`<-chan T`) can only receive. A
  `Channel[T]` converts to either. Make one with `make(Channel[T], size)`.
  `<-ch` receives, and `v, ok := <-ch` sets `ok` to `false` once `ch` is
  closed and empty.
- `slice[T]`, `dict[K, V]` and `array[T, N]` are type names with type
  arguments. The `N` of `array` is a constant expression. `array([1, 2, 3])`
  counts its elements and takes their type: it is `[...]int{1, 2, 3}`, an
  `array[int, 3]`.
- `set[T]` is a set of unique values, Go's `map[T]struct{}`. `T` must be
  comparable, as a Go map key. Go code can use a Pun set, and Pun code can
  use a Go `map[T]struct{}` as a set (§6.5).
- `str`, `int`, `float64` and the other basic types are identifiers. `str` is
  Go's `string` and `char` is Go's `rune`; `str(x)` and `char(x)` convert.
- `Empty` is the empty struct, Go's `struct{}`, and `Empty()` is its value
  `struct{}{}`: `make(Channel[Empty])`, `dict[str, Empty]()`. A package can
  declare its own type named `Empty`. Pun has no other inline struct types:
  a struct with fields is declared with a name.
- Any other type name with type arguments is a generic type: `Stack[int]`,
  `Pair[str, int]`. `Stack[int]()` and `Pair[str, int](Key="a")` are struct
  literals, and `Max[float64](1, 2)` calls a generic function with explicit
  type arguments.
- A type can also be a value, as in Go: `make(slice[int], 0, n)`.

---

## 5. Statements

```ebnf
Block        = ":" newline indent Statement { Statement } dedent .

Statement    = SimpleStmt EOS | CompoundStmt .
EOS          = newline | (* nothing, when the previous token is dedent *) .

SimpleStmt   = ExprStmt | ShortVarDecl | Assignment | AugAssignment
             | VarDecl | ConstDecl | TypeDecl | ReturnStmt | BreakStmt | ContinueStmt
             | FallthroughStmt | GotoStmt | SendStmt | GoStmt | DeferStmt | "pass" .
SendStmt     = Expression "<-" Expression .
GoStmt       = "go" ( Expression | FuncLit ) .
DeferStmt    = "defer" ( Expression | FuncLit ) .
ExprStmt     = Expression .
ShortVarDecl = ExpressionList ":=" ExpressionList .
Assignment   = ExpressionList "=" ExpressionList .
AugAssignment = Expression AugOp Expression .
AugOp        = "+=" | "-=" | "*=" | "/=" | "%=" | "&=" | "|=" | "^="
             | "<<=" | ">>=" | "&^=" .
ReturnStmt   = "return" [ ExpressionList ] .
BreakStmt    = "break" [ identifier ] .
ContinueStmt = "continue" [ identifier ] .
FallthroughStmt = "fallthrough" .
GotoStmt     = "goto" identifier .

CompoundStmt = IfStmt | WhileStmt | ForStmt | SwitchStmt | SelectStmt | LabeledStmt .
IfStmt       = "if" Condition Block { "elif" Condition Block } [ "else" Block ] .
Condition    = Expression | Primary "fails" [ "as" identifier ] .
WhileStmt    = "while" Expression Block .
ForStmt      = "for" ForTargets "in" Expression Block .
ForTargets   = identifier [ "," identifier ] .
SwitchStmt   = "switch" [ Expression ] ":" newline indent CaseClause { CaseClause } dedent .
CaseClause   = "case" CaseValue { "|" CaseValue } Block | "default" Block .
CaseValue    = BitXor .
SelectStmt   = "select" ":" newline indent CommClause { CommClause } dedent .
CommClause   = "case" ( SendStmt | Expression | ShortVarDecl | Assignment ) Block
             | "default" Block .
LabeledStmt  = identifier ":" [ newline ] Statement .

ExpressionList = Expression { "," Expression } .
```

- **EOS:** A simple statement that ends with a function literal ends with the
  literal's `dedent`. Thus, it needs no `newline`:

  ```
  double := func(x: int) -> int:
      return x * 2
  print(double(21))
  ```

- The left side of `:=` must be identifiers. The left side of `=` and of
  `AugOp` must be assignable. The parser accepts expressions there. A later
  check verifies them.
- `ForTargets` can be `_`. `for i in range(n)`, `for i, v in enumerate(xs)` and
  `for k, v in m.items()` are ordinary `ForStmt`s. Lowering handles them.
- `range(n)` counts from 0 to `n - 1` and `range(a, b)` from `a` to
  `b - 1`. `range(a, b, step)` adds `step` each time. The step is a
  non-zero integer constant; a negative step counts down while the value is
  greater than `b`: `range(len(xs) - 1, -1, -1)` gives the indexes of `xs`
  from last to first.
- `for x in xs` gives the elements of a slice or array, the keys of a dict, the
  values of a channel or iterator, and the chars of a string, as Go's `range`
  does. Lowering finds the type with `go/types`.
- `switch` without a subject has no tag, as in Go. Each case then
  has one `Expression`, which is a condition (for example `case x > 0:`). `|`
  does not separate values there.
- In `case`, `|` separates values. A case value is parsed at the `BitXor`
  level, so a bitwise or needs parentheses: `case (a | b):`.
- `switch type(x) as v:` is a type switch, `switch v := x.(type)` in Go. The
  case values are types or `nil`, separated by `|`. `as v` can be left out.
- `go f(x)` and `defer f(x)` take a call. `go func():` followed by a block
  runs the block in a new goroutine: it is Go's `go func() { ... }()`. The
  same holds for `defer func():`.
- `ch <- v` sends. A `select` case is a send, a receive `<-ch`, or an
  assignment from a receive: `case v := <-ch:` or `case v, ok := <-ch:`.
- A label is on the line of its statement (`outer: for x in xs:`) or on its
  own line before it (`done:`, then the statement on the next line, at the
  same indentation). A label at the end of a block needs `pass` after it.
- `goto Label` and `fallthrough` work as in Go. The Go compiler checks where
  they are allowed.
- There are no one-line blocks. `if x: return` is an error. The block always
  starts on a new line.
- `if f() fails as err:` runs the block when the call returns an error that
  is not nil: `if err := f(); err != nil {`. The `Primary` must be a call
  that returns only `error`. `as err` names the error in the `if`, `elif`
  and `else` blocks. Without it, the error has no name. `fails` has this
  meaning only here; elsewhere it is an ordinary name.

---

## 6. Expressions

### 6.1 Precedence
From lowest to highest. `and`, `or` and `not` bind less tightly than
comparisons, so `a < b and c < d` needs no parentheses. Lowering adds Go
parentheses where Go has a different order.

| Level | Operators | Associativity |
|---|---|---|
| 1 | `->` (lambda) | right |
| 2 | `or` | left |
| 3 | `and` | left |
| 4 | `not` (unary) | — |
| 5 | `==` `!=` `<` `<=` `>` `>=` `in` `not in` `is` `is not` | none |
| 6 | `\|` | left |
| 7 | `^` | left |
| 8 | `&` `&^` | left |
| 9 | `<<` `>>` | left |
| 10 | `+` `-` | left |
| 11 | `*` `/` `%` | left |
| 12 | `as` `as?` | left |
| 13 | `-` `+` `^` `ref` `deref` `<-` (unary) | — |
| 14 | `.x` `[i]` `(args)` | left |

Comparisons do not chain. `a < b < c` is a syntax error, because readers
could expect two different meanings.

### 6.2 Productions

```ebnf
Expression = Lambda | OrExpr .
OrExpr     = AndExpr { "or" AndExpr } .
AndExpr    = NotExpr { "and" NotExpr } .
NotExpr    = "not" NotExpr | Comparison .
Comparison = BitOr [ CompOp BitOr ] .
CompOp     = "==" | "!=" | "<" | "<=" | ">" | ">="
           | "in" | "not" "in" | "is" | "is" "not" .
BitOr      = BitXor { "|" BitXor } .
BitXor     = BitAnd { "^" BitAnd } .
BitAnd     = Shift { ( "&" | "&^" ) Shift } .
Shift      = Sum { ( "<<" | ">>" ) Sum } .
Sum        = Term { ( "+" | "-" ) Term } .
Term       = AsExpr { ( "*" | "/" | "//" | "%" ) AsExpr } .
AsExpr     = Unary { ( "as" | "as?" ) Type } .
Unary      = ( "-" | "+" | "^" | "ref" | "deref" | "<-" ) Unary | Primary .

Primary    = Operand { Selector | Index | Call } [ Try ] .
Try        = "?" [ Expression ] .
Selector   = "." identifier .
Index      = "[" ( Slice | TypeArg { "," TypeArg } [ "," ] ) "]" .
Slice      = [ Expression ] ":" [ Expression ] [ "," "cap" "=" Expression ] .
Call       = "(" [ Argument { "," Argument } [ "," ] ] ")" .
Argument   = Expression | "*" Expression | identifier "=" Expression .

Operand    = Literal | identifier | "(" Expression ")" | NamedExpr
           | ListLit | DictLit | SetLit | ListComp | DictComp | SetComp
           | FuncLit .
NamedExpr  = "(" identifier ":=" Expression ")" .
Literal    = int_lit | float_lit | string_lit | fstring_lit
           | "true" | "false" | "nil" .
```

- `x as T` is the Go type assertion `x.(T)`. It panics if `x` does not hold a
  `T`. `as` binds tighter than `*`, so `x as int + 1` is `(x as int) + 1`.
- `v, ok := x as? T` is `v, ok := x.(T)`. `as?` is valid only as the one value
  of an assignment with two targets. `as?` is one token: no space before `?`.
- `f()?` returns the error of the call to the caller. The `?` comes right
  after the `)` of a call whose last result is `error`, and the function
  must have `error` as its last result. `x := f()?` is `x, err := f()`,
  then `if err != nil { return <zero values>, err }`. A call used as a
  statement is `if err := f(); err != nil {`. An expression after `?` is
  returned instead of the error, and `err` in it is the error of the call:
  `f()? e"load {path}: {err}"`. `?` is valid only on the outer call of an
  expression statement, or of the one value on the right of `:=` or `=`.
  It is not valid in a lambda yet.
- `is` and `is not` compare with `nil` only. A later check verifies this.
- `NamedExpr` is valid only in the condition of `if`, `elif`, `while` and
  `switch`. It becomes the Go init statement: `if (v := f()) > 0:` becomes
  `if v := f(); v > 0 {`.
- `Index` is also used for type arguments: `slice[int]()` and
  `heapq.NewHeapByKey[User](...)`. The resolver decides whether the arguments
  are values or types.
- `ref T` is the Go pointer type `*T`. `ref x` is `&x` and `deref p` is `*p`.
  `p is nil` checks for a nil pointer. `(ref T)(p)` converts `p` to the
  pointer type `*T`, as Go's `(*T)(p)`.
- A call is a struct literal when it has keyword arguments, or when it calls a
  struct declared in the package: `Point(X=1, Y=2)` is `Point{X: 1, Y: 2}`,
  `Point(1, 2)` is `Point{1, 2}` and `ref Node(Value=1)` is `&Node{Value: 1}`.
  A struct literal cannot mix keyword and positional arguments. A struct type
  of an imported package with no arguments is its zero value:
  `bytes.Buffer()` is `bytes.Buffer{}`.
- `identifier "=" Expression` in a call is a keyword argument. Only struct
  literals accept it.

### 6.3 Slice, dict and set literals

```ebnf
ListLit  = "[" [ Expression { "," Expression } [ "," ] ] "]" .
DictLit  = "{" [ KeyValue { "," KeyValue } [ "," ] ] "}" .
KeyValue = Expression ":" Expression .
SetLit   = "{" Expression { "," Expression } [ "," ] "}" .
```

- `{a, b}` is a set literal and `{k: v}` is a dict literal: the parser reads
  the first expression, then looks for `:`. `{}` is an empty dict, or an empty
  set when its target is a set type: `var seen: set[str] = {}`.

- A slice literal is a Go slice and a dict literal is a Go map. The element
  types come from the elements, as in a generic call: `[1, 2.5]` is
  `[]float64{1, 2.5}`. Lowering finds them with `go/types`.
- `T(lit)` with `T` a `slice`, `dict` or `array` type gives the literal type
  `T`: `slice[float64]([1, 2])` is `[]float64{1, 2}`. A nested literal takes
  its type from `T` when `T`'s element type is a `slice`, `dict` or `array`
  type: `slice[slice[int]]([[1], []])` is `[][]int{{1}, {}}`. Otherwise it gets
  its type from its elements: in `slice[any]([[1]])`, `[1]` is `[]int{1}`.
- `var x: T = lit` is the same as `var x = T(lit)`.
- `T()` is an empty literal and `T(x)` with any other `x` is a conversion:
  `slice[byte]("hi")` is `[]byte("hi")`.
- A literal takes the type of its target when the target is a slice, array
  or dict type. The targets are the type of a `var`, the left side of `=`, a
  struct field, an element of a typed literal and a result in `return`:
  `Stats(Values=[1, 2])` with `Values: slice[float64]` is
  `Stats{Values: []float64{1, 2}}`, and `return {}` in `-> dict[str, int]`
  is `return map[string]int{}`. An argument of a call is a target only for
  an empty literal: `count([])`.
- An empty literal (`[]` or `{}`) without a target needs a type:
  `x := []` is an error; write `x := slice[int]()`. So does a literal whose
  elements have no common type and no target: `slice[any]([1, "a"])`.
- A call of a generic function whose type arguments Go cannot infer from the
  arguments takes them from the same targets: with
  `func NewStack[T]() -> ref Stack[T]`, `var s: ref Stack[str] = NewStack()`
  is `NewStack[string]()`, and so is `return NewStack()` in
  `-> ref Stack[str]`.

### 6.4 Comprehensions

```ebnf
ListComp = "[" Expression CompFor { CompFor | CompIf } "]" .
DictComp = "{" Expression ":" Expression CompFor { CompFor | CompIf } "}" .
SetComp  = "{" Expression CompFor { CompFor | CompIf } "}" .
CompFor  = "for" ForTargets "in" OrExpr .
CompIf   = "if" OrExpr .
```

- The parser reads the first expression, then looks at the next token. `for`
  makes a comprehension. `,` or `]` makes a slice literal.
- `CompFor` and `CompIf` use `OrExpr`, so a lambda in these positions needs
  parentheses.
- A `for` clause takes the same targets as a `for` loop: `for x in xs`,
  `for i, v in enumerate(xs)`, `for k, v in m.items()`, `for i in range(n)`.
- The element type comes from the expression. `[x * 2 for x in xs if x > 0]`
  lowers to a function that appends to a `[]int` in a loop and returns it;
  a dict comprehension fills a `map[K]V` and a set comprehension a
  `map[T]struct{}`.
- With a target (§6.3), a comprehension builds the target type instead:
  `var all: slice[any] = [n for n in range(3)]` appends to a `[]any`. The
  elements must be assignable to the element type; numbers are not
  converted, so an `int` element needs `float64(x)` for a `slice[float64]`.


### 6.5 Sets

`set[T]` is Go's `map[T]struct{}`. Each operation lowers to plain Go:

| Pun | Go |
|---|---|
| `s := {"a", "b"}` | `s := map[string]struct{}{"a": struct{}{}, "b": struct{}{}}` |
| `s := set[str]()` | `s := map[string]struct{}{}` |
| `s := set(xs)` | a loop that adds each element of `xs` |
| `s.add(x)` | `s[x] = struct{}{}` |
| `s.remove(x)` | `delete(s, x)` |
| `s.clear()` | `clear(s)` |
| `s.update(t)` | `maps.Copy(s, t)` |
| `s.copy()` | `maps.Clone(s)` |
| `s.equal(t)` | `maps.Equal(s, t)` |
| `if x in s:` | `if _, ok := s[x]; ok {` |
| `len(s)`, `for x in s:` | `len(s)`, `for x := range s` |

- `set(xs)` takes a slice, an array, a dict (its keys), a channel or an
  iterator such as `iter.Seq[T]`. `set()` is an error; an empty set needs a
  type: `set[int]()`.
- `s.union(t)`, `s.intersection(t)` and `s.difference(t)` make a new set.
  `s.issubset(t)` and `s.issuperset(t)` report whether every element of one
  set is in the other. They lower to a function literal with a loop.
- `add`, `remove`, `update` and `clear` change the set. `add` is a statement.
- `x in s` and `x not in s` work on sets and dicts (the keys). In other
  expressions than the condition of an `if`, `x in s` lowers to a function
  literal.
- `in` and `not in` also work on a `str`, a slice and an array. On a `str`,
  the left side is a `str` (`strings.Contains`) or a `char`
  (`strings.ContainsRune`). On a slice, `x in xs` is `slices.Contains(xs, x)`.
  On an array it is a function literal with a loop. Other types are an
  error.
- A set has no order, as a Go map: `for x in s` gives the elements in a
  random order.
- `var s: set[int]` is a nil set, as a nil Go map: `s.add(1)` panics. Use
  `set[int]()` or a literal.
- `==` is not valid for sets, as for Go maps. Use `s.equal(t)`.
- A named set type with its own method `add` (or any other set method name)
  keeps its method.

### 6.6 Lambdas

```ebnf
Lambda       = LambdaParams "->" ( Expression
                                 | newline indent Statement { Statement } dedent ) .
LambdaParams = identifier
             | "(" [ LambdaParam { "," LambdaParam } [ "," ] ] ")" .
LambdaParam  = identifier [ ":" Type ] .
```

- The body is one expression on the same line, or an indented block when
  `->` ends the line. A block uses `return` as a function does:

  ```
  slices.SortFunc(users, (a, b) -> cmp.Compare(a.Age, b.Age))
  http.HandleFunc("/users", (w, r) ->
      names := load()
      fmt.Fprintln(w, names)
  )
  ```

- The parameter and result types come from the target: the parameter of
  the called function, the type of the variable in `var f: T = ...` and
  `f = ...`, or a field or element of a typed literal: `Handler(fn=(x) -> x * 2)`. Without a target, write the parameter types: `(x: int) -> x * 2`.
  The result type then comes from the expression. A block lambda without a
  target has no result.
- `->` is right-associative, so `x -> y -> x + y` is a lambda that returns a
  lambda.
- **Disambiguation.** An identifier followed by `->` starts a lambda. For `(`,
  the parser finds the matching `)`. If the next token is `->`, the
  parenthesized part is a lambda parameter list. Otherwise it is an
  expression. In an expression, `->` can follow `)` only in `func(...) -> T`,
  and that form starts with `func`. Thus, the rule has no conflicts.
- An expression body cannot be an assignment. Use a block for statements.

### 6.7 Function literals

```ebnf
FuncLit = "func" Signature Block .
```

- In expression position, `func(` always starts a function literal, never a
  function type. (A function type as a type argument in an expression, as in
  `slice[func(int) -> str]()`, comes later.)
- Inside brackets, the block follows the closure block rule (§1.3).

---

## 7. Decisions to review

| # | Subject | Decision in this grammar |
|---|---|---|
| 1 | Indentation | Spaces only. A tab in indentation is an error. |
| 2 | One-line blocks | Not allowed. A block always starts on a new line. |
| 3 | `:` or `->` at end of line inside brackets | Always starts a closure or lambda block (§1.3). |
| 4 | Chained comparisons | Syntax error. |
| 5 | Operator precedence | Word operators bind less tightly than comparisons (§6.1). Lowering adds parentheses for Go. |
| 6 | `&^` precedence | Same as `&`. |
| 7 | Bitwise not | `^x`, as in Go. There is no `~`. |
| 8 | `if` with init | Only with a parenthesized `NamedExpr`. |
| 9 | Dotted imports | `import net.http` means the Go path `net/http`. |
| 10 | Labels | On any statement, as in Go. |

## 8. Open questions

1. **Chars.** Settled: `'a'` is a `char` (Go's `rune`), and strings use `"`.
2. **Conditional expression.** `a if c else b`. Go has no equivalent.
   Should Phase 1 include it?
3. **Named results.** Pun has none. Results are only types.
