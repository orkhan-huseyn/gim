# Examples

Each file is one program. Run one with:

```bash
gim run examples/fibonacci.gim
```

No `go.mod` or `gim.mod` is needed. `gim` keeps the generated Go code in the
user cache directory, so nothing is written next to the examples.
`go test ./internal/build` runs every example and checks its output.

| Example | Shows |
|---|---|
| `hello.gim` | `print` |
| `fibonacci.gim` | recursion, loops, tuple assignment |
| `fizzbuzz.gim` | `if`/`elif`/`else`, `range(a, b)` |
| `primes.gim` | `while`, `bool` results |
| `collatz.gim` | `match`, `//` |
| `errors.gim` | errors as values, multiple results, `is not nil` |
| `shapes.gim` | interfaces, embedding, `type` declarations, `sort.Interface` |
| `structs.gim` | structs, methods, `ref` and `deref`, `String()` |
| `collections.gim` | lists, dicts and arrays, typed literals |
| `linkedlist.gim` | `ref` pointers, `nil`, pointer receivers |
