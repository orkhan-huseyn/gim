# Gim

Gim is a programming language with Python-like syntax that compiles to Go.
Gim programs run at the speed of Go, use the Go toolchain, and can import
any Go package. Go code can import Gim packages too.

```python
import cmp, slices, net.http

struct User:
    Name: str
    Age: int

func main():
    users := [User("Ada", 36), User("Bob", 25)]
    slices.SortFunc(users, (a, b) -> cmp.Compare(a.Age, b.Age))
    print([u.Name for u in users if u.Age > 30])

    http.HandleFunc("/hello", (w, r) ->
        w.Write(list[byte]("hi"))
    )
```

## Install

Gim needs Go 1.23 or later.

```bash
go install github.com/orkhan-huseyn/gim/cmd/gim@latest
```

## Use

```bash
gim run examples/hello.gim
```

```bash
gim build myapp/
```

```bash
gim test ./...
```

## Learn more

- [examples/](examples/) has small programs, one feature each.
- [docs/grammar.md](docs/grammar.md) is the full syntax.

Gim is young and changes often.

## License

[MIT](LICENSE)
