# Examples

Each file is one program. Run one with:

```bash
pun run examples/fibonacci.pun
```

No `go.mod` or `pun.mod` is needed. `pun` keeps the generated Go code in the
user cache directory, so nothing is written next to the examples.
`go test ./internal/build` runs every example and checks its output. It
starts `server.pun` on a free port and sends it requests. Start it yourself
with `PORT=8080 pun run examples/server.pun`.

| Example | Shows |
|---|---|
| `hello.pun` | `print` |
| `fibonacci.pun` | recursion, loops, tuple assignment |
| `fizzbuzz.pun` | `if`/`elif`/`else`, `range(a, b)` |
| `primes.pun` | `while`, `bool` results |
| `collatz.pun` | `switch`, integer division |
| `errors.pun` | errors as values, multiple results, `is not nil` |
| `server.pun` | an HTTP server: lambda handlers, JSON with struct tags, a mutex |
| `shapes.pun` | interfaces, embedding, `type` declarations, `sort.Interface` |
| `typeswitch.pun` | type switches, `as` and `as?` |
| `targets.pun` | literals and generic calls typed by their target, `array([...])` |
| `concurrency.pun` | goroutines, channels, `select`, `defer`, a mutex and a WaitGroup |
| `enums.pun` | enums, `switch` on members, Go typed constants as enums |
| `generics.pun` | type parameters, constraints, type sets, generic structs |
| `goenums.pun` | typed constants of Go packages (`time`, `reflect`, `go/token`) as enums |
| `structs.pun` | structs, methods, `ref` and `deref`, `String()` |
| `collections.pun` | slices, dicts, sets and arrays, typed literals |
| `linkedlist.pun` | `ref` pointers, `nil`, pointer receivers |
| `lambdas.pun` | `x -> expr`, block lambdas, types from the target |
| `comprehensions.pun` | slice and dict comprehensions, `enumerate`, f-strings |
