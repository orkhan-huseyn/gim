---
name: go-to-pun
description: Port Go source code to Pun (.pun), the indentation-based language that compiles to Go. Use this whenever the user wants to convert, translate, rewrite or port Go code, a .go file, a Go package or a Go snippet into Pun, asks "what does this look like in Pun", wants a Pun version of a Go example, or is adding Pun examples/docs based on existing Go code — even if they only paste Go and say "make it Pun".
---

# Port Go to Pun

Pun is Go with a readable syntax: same semantics, same runtime, same
packages. A port is a **syntax translation, not a redesign**. Keep every
behavior, name, exported identifier and package the Go code has; change
only how it is written. Go code can import Pun packages and back, so
exported names must stay exactly the same.

The full syntax is in `docs/grammar.md` of the Pun repo; read the relevant
section when a construct is not covered below. For worked examples, each
`examples/<name>.pun` has the Go it compiles to in `website/go/<name>.go`
(ignore the `//line` comments): find the example closest to the code you
are porting and read both sides.

## Workflow

1. **Read the Go code fully** before writing anything. Note the package,
   imports, `iota` blocks, error-handling patterns, C-style loops and
   anything in "Not in Pun" below.
2. **Translate file by file**, one `.go` → one `.pun` with the same base
   name (`server.go` → `server.pun`, `x_test.go` → `x_test.pun`). Drop the
   `package` line: the package is the directory name, or `main` if the
   file declares `func main`.
3. **Use Pun's forms where they make the code clearer** (see "Prefer" below),
   but readability wins over compactness: never fold a clear loop into a
   dense one-liner just because Pun allows it.
4. **Verify by compiling.** If `pun` is not installed, build it once into
   a temp dir from the Pun repo: `go build -o <tmp>/pun ./cmd/pun`. For a
   program, `pun run x.pun` compiles and runs it; prefer it to `pun build`,
   which leaves a binary in the current directory (delete it if you used
   it). Fix every error; errors point at `.pun` lines. If the Go program
   has a `main`, run both and `diff` the output (`go run x.go` vs
   `pun run x.pun`).
   For a package with tests, port the tests too and run `pun test <dir>`.
5. **Report** what you ported, how you verified it, and anything you had
   to restructure because Pun lacks the Go form.

## Core translation

| Go | Pun |
|---|---|
| `package x` | *(removed)* |
| `import ( "fmt"; "net/http" )` | `import fmt, net.http` |
| `import h "net/http"` | `import net.http as h` |
| `import "github.com/a/b"` | `import "github.com/a/b" as b` |
| `func f(a, b int) (int, error) {` | `func f(a, b: int) -> (int, error):` |
| `func (s *Srv) Run() {` | `func (s: ref Srv) Run():` |
| `func f(xs ...int)` / `f(ys...)` | `func f(*xs: int)` / `f(*ys)` |
| `func Map[T any, U comparable]` | `func Map[T, U: comparable]` |
| `string`, `rune` | `str`, `char` |
| `[]T`, `[N]T`, `map[K]V`, `map[T]struct{}` | `slice[T]`, `array[T, N]`, `dict[K, V]`, `set[T]` |
| `chan T`, `chan<- T`, `<-chan T` | `Channel[T]`, `SendChannel[T]`, `ReceiveChannel[T]` |
| `struct{}` / `struct{}{}` | `Empty` / `Empty()` |
| `*T`, `&x`, `*p` | `ref T`, `ref x`, `deref p` |
| `p == nil`, `p != nil` | `p is nil`, `p is not nil` |
| `&&`, `\|\|`, `!` | `and`, `or`, `not` |
| `else if` | `elif` |
| `for cond {` / `for {` | `while cond:` / `while true:` |
| `for i := 0; i < n; i++ {` | `for i in range(n):` |
| `for i := a; i < b; i++ {` | `for i in range(a, b):` |
| `for i := a; i < b; i += 2 {` / `for i := n - 1; i >= 0; i-- {` | `for i in range(a, b, 2):` / `for i in range(n - 1, -1, -1):` |
| `for i, v := range xs {` | `for i, v in enumerate(xs):` |
| `for _, v := range xs {` | `for v in xs:` |
| `for k, v := range m {` | `for k, v in m.items():` |
| `for k := range m {` / `for v := range ch {` | `for k in m:` / `for v in ch:` |
| `for range n {` | `for _ in range(n):` |
| `i++`, `i--` | `i += 1`, `i -= 1` |
| `T{X: 1, Y: 2}` / `&T{X: 1}` | `T(X=1, Y=2)` / `ref T(X=1)` |
| `[]int{1, 2}` / `[]int{}` | `[1, 2]` / `slice[int]()` |
| `map[string]int{"a": 1}` / `map[string]int{}` | `{"a": 1}` / `dict[str, int]()` |
| `x.(T)` / `v, ok := x.(T)` | `x as T` / `v, ok := x as? T` |
| `switch v := x.(type) {` | `switch type(x) as v:` |
| `case 1, 2:` | `case 1 \| 2:` |
| `const ( A T = iota; B; C )` | `enum T:` with members `A`, `B`, `C`; used as `T.A` |
| `go func() { ... }()` | `go func():` + indented block |
| `defer func() { ... }()` | `defer func():` + indented block |
| `fmt.Println(a, b)` | `print(a, b)` |
| `fmt.Sprintf("%v and %.2f", x, y)` | `f"{x} and {y:.2f}"` |
| `fmt.Errorf("load %s: %w", p, err)` | `e"load {p}: {err}"` |
| `errors.New("boom")` | `e"boom"` |
| `` `json:"name,omitempty"` `` tag | `Name: str @tag(json="name,omitempty")` |
| `// comment` | `# comment` |

Blocks use `:` and 4-space indentation, never one-line blocks (`if x: return`
is an error). An empty block or struct body is `pass`. Inside `(`, `[`, `{`
line breaks are free, except that `:` or `->` ending a line opens a block.

## Prefer (idiomatic Pun)

Apply these when they read better than the literal translation:

- **Errors:** `x, err := f(); if err != nil { return zero, err }` →
  `x := f()?`. When the error is wrapped:
  `x := f()? e"read {path}: {err}"`. For a call that returns only `error`
  and is handled locally: `if f() fails as err:`. Keep the explicit form
  when the handling does more than return (logging, retry, fallback values).
  `?` is not allowed inside lambdas yet.
- **Membership:** `strings.Contains(s, x)` → `x in s`;
  `slices.Contains(xs, x)` → `x in xs`; `_, ok := m[k]; if ok` → `if k in m:`.
- **Sets:** a `map[T]struct{}` or `map[T]bool` used only as a set →
  `set[T]` with `s.add(x)`, `s.remove(x)`, `x in s`. Only convert
  `map[T]bool` when no code reads a `false` value from it.
- **Formatting:** `fmt.Sprintf`/`fmt.Errorf` → f-strings / e-strings.
  `%s`, `%d`, `%v` all become plain `{x}`; keep width/precision verbs
  as `{x:.2f}`, `{n:5d}`, `{s:q}`. An expression inside `{}` cannot contain
  `"`; bind it to a variable first.
- **Enums:** every `iota` const block with a named type → `enum`. Uses of
  `Red` become `Color.Red`. Pun generates `String()` for an enum, and an
  enum cannot declare its own (the build fails with "method already
  declared"). So a hand-written `String()` must go. The generated one
  returns the member name, or `Color(7)` for any other value. If the Go
  `String()` returned something else (other text, or a fallback such as a
  `default:` branch), the output changes. Then either keep `type Color int`
  with one `const Red: Color = 0` per line and the original `String()`, or
  use the enum and name the change in your report. An enum member is the
  Go constant `Color_Red`, not `Red`, so if other Go code imports these
  constants, say that too.
- **Lambdas:** `func(a, b T) int { return expr }` passed as an argument →
  `(a, b) -> expr`. Multi-statement callbacks → `(w, r) ->` with an
  indented block. Keep `func(...)` literals when assigned to an untyped
  variable and the types are not obvious.
- **Comprehensions:** a loop that only builds a new slice/dict/set with an
  optional filter → `[f(x) for x in xs if cond]`. Leave loops with side
  effects, early exits or multiple outputs as loops. A comprehension always
  returns a non-nil value, while Go's `var res []T` + `append` stays `nil`
  when nothing is added. That shows up as JSON `[]` instead of `null` and in
  `== nil` checks. If the result is encoded or compared with nil, keep
  the loop.

## Not in Pun (restructure these)

These Go forms have no Pun syntax; rewrite them as shown. Do not invent
syntax to cover them.

| Go | Write in Pun |
|---|---|
| `var ( ... )` / `const ( ... )` blocks (non-iota) | one `var`/`const` per line |
| a step that is not an integer constant (`i += k`, `i *= 2`) | `while` loop |
| `for` with complex init/post | `while` with the init before and the post at the end of the body (watch `continue`: put the post before it) |
| `if v, ok := m[k]; ok {` | `v, ok := m[k]` then `if ok:` (or `if k in m:` if `v` is unused) |
| `if x := f(); x > 0 {` / `switch x := f(); x {` | assign on the line before |
| ternary-like `if/else` assignments | keep the `if/else` statement |
| named results / naked `return` | declare locals, return them explicitly |
| anonymous struct types `struct{ A int }{...}` | declare a named `struct` |
| inline constraints `[T interface{ M() }]` | declare a named `interface`, use `[T: Name]` |
| `x := []` style untyped empties | `slice[T]()`, `dict[K, V]()`, `set[T]()` |
| `func(...)` type used as a type argument in an expression | declare `type Fn func(...) -> T` and use `Fn` |
| `i++` / `i--` | `i += 1` / `i -= 1` |

## Gotchas

- `str(65)` is `"A"`, as in Go; use `strconv.Itoa` or `f"{n}"` for digits.
- `[1, 2.5]` infers `slice[float64]`; mixed types with no common type need
  `slice[any]([...])`.
- An empty literal needs a type unless it has a typed target (a `var`
  with a type, a typed struct field, a `return` in a typed function).
- `a < b < c` is a syntax error; write `a < b and b < c`.
- Bitwise `|` in a `case` needs parentheses: `case (a | b):`.
- A dict literal keeps each value on its key's line.
- Comments use `#`; Go doc comments (`// Foo does…`) become `# Foo does…`.
- Do not mention any other language when writing comments or docs about
  Pun; compare only with Go.
