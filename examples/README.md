# Examples

Each directory is one program. Run one with:

```bash
gim run examples/fibonacci/main.gim
```

No `go.mod` or `gim.mod` is needed. `gim` keeps the generated Go code in the
user cache directory, so nothing is written next to the examples.
`go test ./internal/build` runs every example and checks its output.

| Example | Shows |
|---|---|
| `hello` | `print` |
| `fibonacci` | recursion, loops, tuple assignment |
| `fizzbuzz` | `if`/`elif`/`else`, `range(a, b)` |
| `primes` | `while`, `bool` results |
| `collatz` | `match`, `//` |
| `errors` | errors as values, multiple results, `is not None` |
