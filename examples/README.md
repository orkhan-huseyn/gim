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
| `errors.gim` | errors as values, multiple results, `is not None` |
| `structs.gim` | structs, methods, `ref` and `deref`, `String()` |
| `linkedlist.gim` | `ref` pointers, `None`, pointer receivers |
