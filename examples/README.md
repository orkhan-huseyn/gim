# Examples

Each file is one program. Run one with:

```bash
gim run examples/fibonacci.gim
```

No `go.mod` or `gim.mod` is needed. `gim` keeps the generated Go code in the
user cache directory, so nothing is written next to the examples.
`go test ./internal/build` runs every example and checks its output. It
starts `server.gim` on a free port and sends it requests. Start it yourself
with `PORT=8080 gim run examples/server.gim`.

| Example | Shows |
|---|---|
| `hello.gim` | `print` |
| `fibonacci.gim` | recursion, loops, tuple assignment |
| `fizzbuzz.gim` | `if`/`elif`/`else`, `range(a, b)` |
| `primes.gim` | `while`, `bool` results |
| `collatz.gim` | `switch`, `//` |
| `errors.gim` | errors as values, multiple results, `is not nil` |
| `server.gim` | an HTTP server: lambda handlers, JSON with struct tags, a mutex |
| `shapes.gim` | interfaces, embedding, `type` declarations, `sort.Interface` |
| `typeswitch.gim` | type switches, `as` and `as?` |
| `concurrency.gim` | goroutines, channels, `select`, `defer`, a mutex and a WaitGroup |
| `enums.gim` | enums, `switch` on members, Go typed constants as enums |
| `generics.gim` | type parameters, constraints, type sets, generic structs |
| `goenums.gim` | typed constants of Go packages (`time`, `reflect`, `go/token`) as enums |
| `structs.gim` | structs, methods, `ref` and `deref`, `String()` |
| `collections.gim` | lists, dicts and arrays, typed literals |
| `linkedlist.gim` | `ref` pointers, `nil`, pointer receivers |
| `lambdas.gim` | `x -> expr`, block lambdas, types from the target |
| `comprehensions.gim` | list and dict comprehensions, `enumerate`, f-strings |
