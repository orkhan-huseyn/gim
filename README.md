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

## Learn more

- [examples/](examples/) has small programs, one feature each.
- [docs/grammar.md](docs/grammar.md) is the full syntax.

Pun is young and changes often.

## License

[MIT](LICENSE)
