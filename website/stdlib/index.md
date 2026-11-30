# Standard library

Pun code can use all of Go's standard library, and any other Go package.
Import a package by its path, with dots in place of slashes, and call it as
in Go:

```
import fmt, strings, net.http as h

func main():
    words := strings.Fields("go and pun")
    fmt.Println(len(words))
    h.ListenAndServe(":8080", nil)
```

Read [Go's package documentation](https://pkg.go.dev/std) for everything
there. Nothing in Go's standard library is replaced or hidden.

The pages in this section describe only what Pun **adds** to Go:

- [Str and char](./str): text, characters, f-strings and e-strings.
- [Slice](./slice): `slice[T]` and `array[T, N]`.
- [Dict](./dict): `dict[K, V]`.
- [Set](./set): `set[T]`, a built-in type for unique values.
