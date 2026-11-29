<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/logo/pun-logo-dark.svg">
    <img src="docs/logo/pun-logo.svg" alt="Pun" width="320">
  </picture>
</p>

# Pun

Pun is Go, made more readable and simpler to write. It compiles to Go, so
Pun programs run at the speed of Go, use the Go toolchain, and can import
any Go package. Go code can import Pun packages too.

```
import cmp, slices, net.http

struct User:
    Name: str
    Age: int

func main():
    users := [User("Ada", 36), User("Bob", 25)]
    slices.SortFunc(users, (a, b) -> cmp.Compare(a.Age, b.Age))
    print([u.Name for u in users if u.Age > 30])

    http.HandleFunc("/hello", (w, r) ->
        w.Write(slice[byte]("hi"))
    )
```

## Install

Pun needs Go 1.23 or later.

```bash
go install github.com/orkhan-huseyn/pun/cmd/pun@latest
```

## Use

```bash
pun run examples/hello.pun
```

```bash
pun build myapp/
```

```bash
pun test ./...
```

## How it works

Pun is a transpiler. `pun` turns your `.pun` files into ordinary Go files,
then gives them to the Go toolchain. Go makes the binary, so a Pun program
has the Go runtime, scheduler and garbage collector, with no extra layer.

```mermaid
flowchart TB
    subgraph read["Read the source"]
        direction LR
        src["<b>main.pun</b>"] --> lex["<b>1. Lexer</b><br/>tokens, with<br/>INDENT and DEDENT"] --> parse["<b>2. Parser</b><br/>Pun syntax tree"]
    end

    subgraph lower["Lower to Go, in two passes"]
        direction LR
        pass1["<b>3. Pass 1</b><br/>Go code with<br/>placeholders"] --> check["<b>4. Type check</b><br/>go/types"] --> infer["<b>5. Inference</b><br/>lambda and<br/>comprehension types"]
        infer -- "changed:<br/>check again" --> check
        infer -- "done" --> pass2["<b>6. Pass 2</b><br/>placeholders<br/>become typed Go"]
    end

    subgraph build["Build with Go"]
        direction LR
        emit["<b>7. Emit</b><br/>.go files in<br/>the user cache"] --> gotool["<b>8. Go toolchain</b><br/>go build<br/>or go test"] --> bin["<b>native binary</b>"]
    end

    read --> lower --> build
```

### The stages

1. **Lexer** (`internal/lexer`). Reads the text and makes tokens. Pun blocks
   use indentation, so the lexer adds an `INDENT` token where a block starts
   and a `DEDENT` token where it ends. Inside brackets, line breaks and
   indentation do not count, except for the indented block that follows a
   `:` or `->` at the end of a line, as in a block lambda. f-strings and
   e-strings stay one token.
2. **Parser** (`internal/parser`). Builds the Pun syntax tree from the
   tokens: statements by recursive descent, expressions by precedence
   climbing.
3. **Lowering, pass 1** (`internal/lower`). Turns each Pun construct into Go
   code that does not need types: `struct` into a Go `struct`, `enum` into
   `const` with `iota`, `ref T` into `*T`, `print` into `fmt.Println`. Where
   the Go form depends on a type, pass 1 writes a placeholder call instead.
   Before each statement it writes a marker that becomes a `//line main.pun:N`
   comment.
4. **Type check.** The pass 1 code is checked with `go/types`, the type
   checker of the Go compiler. It finds the type of every expression, using
   the packages that the file imports.
5. **Inference.** A lambda takes its parameter types from where it is used,
   for example the parameter type of the called function. A comprehension
   takes its element type from its expression. When one of them gets types,
   the code is checked again, so a lambda inside another lambda also gets
   its types.
6. **Lowering, pass 2.** Replaces every placeholder with the real Go code,
   using the types from the check.
7. **Emit.** Writes formatted `.go` files to `<user cache>/pun/<hash>`. Your
   source directory stays clean.
8. **Go toolchain.** Runs `go build` or `go test` in that directory.
   `pun run` builds the program, then starts it.

### What the placeholders do

Some Pun code needs a type before it can become Go. Pass 1 leaves a call to
a placeholder function, and pass 2 replaces it.

| Pun | Pass 1 writes | Pass 2 writes |
|---|---|---|
| `[3, 1, 2]` | `__pun_slice(3, 1, 2)` | `[]int{3, 1, 2}` |
| `{"a": 1}` | `__pun_dict(...)` | `map[string]int{"a": 1}` |
| `(a, b) -> a - b` | `__pun_lambda(func(a __pun_T, b __pun_T) {...})` | `func(a int, b int) int {...}` |
| `for k in m` | `for _, k := range __pun_iter(m)` | `for k := range m` (a dict gives its keys) |
| `[x * 2 for x in xs]` | `__pun_slicecomp(func() {...})` | a function that builds and returns the slice |
| `e"open {path}: {err}"` | `fmt.Errorf(__pun_fmt("open %v: %v"), ...)` | `fmt.Errorf("open %v: %w", ...)` (`%w` for an `error`) |

### One program, step by step

This is `main.pun`:

```
import slices

func main():
    nums := [3, 1, 2]
    slices.SortFunc(nums, (a, b) -> a - b)
    for n in nums:
        print(f"n={n}")
```

**1. Tokens.** The body of `main` is between `INDENT` and `DEDENT`, and the
body of the `for` loop has its own pair:

```
import slices NEWLINE
func main ( ) : NEWLINE
INDENT nums := [ 3 , 1 , 2 ] NEWLINE
       slices . SortFunc ( nums , ( a , b ) -> a - b ) NEWLINE
       for n in nums : NEWLINE
       INDENT print ( f"n={n}" ) NEWLINE
       DEDENT
DEDENT EOF
```

**2. Syntax tree**, written as a nested list:

```
(func main () ()
  (block
    (:= nums (list 3 1 2))
    (call (. slices SortFunc) nums (lambda (a b) (- a b)))
    (for (n) nums
      (block (call print (fstring "n=" (n "") ""))))))
```

**3. Pass 1.** The types of `[3, 1, 2]`, `a`, `b` and the loop are not known
yet, so they are placeholders:

```go
//line main.pun:4
	nums := __pun_slice(3, 1, 2)
//line main.pun:5
	slices.SortFunc(nums, __pun_lambda(func(a __pun_T, b __pun_T) {
		return a - b
	}))
//line main.pun:6
	for _, n := range __pun_iter(nums) {
//line main.pun:7
		fmt.Println(fmt.Sprintf("n=%v", n))
	}
```

**4–6. Type check, inference and pass 2.** `go/types` finds that `nums` is
a `[]int`. `slices.SortFunc` wants a `func(a, b int) int`, so the lambda gets
these types. The loop goes over a slice, so it keeps `_, n`. The final Go
file:

```go
// Code generated by pun. DO NOT EDIT.

package main

import (
	"fmt"
	"slices"
)

//line main.pun:3
func main() {
//line main.pun:4
	nums := []int{3, 1, 2}
//line main.pun:5
	slices.SortFunc(nums, func(a int, b int) int {
		return a - b
	})
//line main.pun:6
	for _, n := range nums {
//line main.pun:7
		fmt.Println(fmt.Sprintf("n=%v", n))
	}
}
```

### Errors point at your Pun code

The `//line` comments tell the Go compiler which Pun line each statement
came from. Go then reports errors, panics and test failures with `.pun`
lines, and `pun` replaces the cache paths with your source paths:

```
main.pun:3: undefined: y
```

Errors that Pun finds itself, such as a lambda without a target type, also
name the `.pun` file, line and column.

### Packages and modules

A directory is a package. A directory tree with a `pun.mod` file is a
module. `pun.mod` has the syntax of `go.mod`.

```mermaid
flowchart TB
    subgraph project["Your module"]
        direction LR
        punmod["pun.mod<br/>pun.sum"] ~~~ punsrc[".pun files"] ~~~ gosrc[".go files"]
    end

    subgraph cache["Cache directory (user cache / pun / hash)"]
        direction LR
        gomod["go.mod, go.sum<br/>copied from<br/>pun.mod, pun.sum"] ~~~ lowered["generated .go files<br/>lowered from .pun,<br/>imported packages first"] ~~~ copied[".go files<br/>copied unchanged"]
    end

    subgraph gotool["Go toolchain"]
        direction LR
        gobuild["<b>go build -mod=mod</b><br/>or go test"] --> out["binary or<br/>test results"]
        gobuild --> sync["new requirements<br/>and checksums go back<br/>to pun.mod and pun.sum"]
    end

    project -- "copy and lower" --> cache --> gotool
```

1. `pun.mod` and `pun.sum` are copied to `go.mod` and `go.sum`.
2. `.go` files are copied as they are. A `.go` file belongs to the package
   of its directory, so Pun and Go code can share a package.
3. Pun packages are lowered in import order, so the type check of a package
   can see the packages it imports. An import cycle is an error.
4. Go adds missing requirements and checksums to `go.mod` and `go.sum`.
   `pun` copies them back to `pun.mod` and `pun.sum`.

A `.pun` file outside a module is built alone and can import only the
standard library.

## Learn more

- [examples/](examples/) has small programs, one feature each.
- [docs/grammar.md](docs/grammar.md) is the full syntax.

Pun is young and changes often.

## License

[MIT](LICENSE)
