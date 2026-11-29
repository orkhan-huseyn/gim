# Get started

Install the `pun` command, write a program and run it. This takes about
five minutes.

::: warning
Pun is in early development. The syntax can still change before v0.1.
:::

## 1. Install

Pun needs [Go 1.23 or later](https://go.dev/dl/). The Go toolchain compiles
the code that Pun generates. Then install Pun:

```sh
go install github.com/orkhan-huseyn/pun/cmd/pun@latest
```

## 2. Write a program

Make a file with the name `hello.pun`. Blocks start after `:` and use
indentation. There are no braces and no semicolons.

```
# hello.pun
func main():
    name := "world"
    print(f"Hello, {name}!")
```

## 3. Run it

```sh
pun run hello.pun
# Hello, world!

pun build hello.pun   # makes a native binary
```

Pun writes the Go code to your user cache directory, so your source
directory stays clean. Errors and stack traces show lines in your `.pun`
file.

## Make a project

A module is a directory with a `pun.mod` file. It has the same syntax as
`go.mod`. A package is a directory: files have no `package` line. `.go`
files in a Pun package are part of the same package.

```text
myapp/
├── pun.mod            # module example.com/myapp
├── main.pun
├── main_test.pun
└── store/
    ├── store.pun
    └── gen.pb.go      # Go files work too
```

```
# main.pun
import fmt
import "example.com/myapp/store" as store
import "github.com/google/uuid" as uuid

func main():
    s := store.New()
    s.Add(uuid.NewString())
    fmt.Println(s.Len())
```

Pun adds missing requirements to `pun.mod` and `pun.sum` when you build, as
`go build -mod=mod` does.

## Commands

| Command | What it does |
| --- | --- |
| `pun run <dir\|file>` | Builds and runs a program. |
| `pun build <dir\|file>` | Makes a native binary with the Go toolchain. |
| `pun test <dir>` | Runs the tests in `_test.pun` and `_test.go` files. `pun test ./...` tests every package. |

## Next: the syntax tour

Types, structs, interfaces, goroutines and more, on one page.
[Take the tour →](./learn)
