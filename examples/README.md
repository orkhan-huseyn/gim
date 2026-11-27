# Examples

Each directory is one program. Run one with:

```bash
gim run examples/fibonacci/main.gim
```

`output.txt` holds the expected output. `go test ./internal/build` runs every
example and compares its output with that file.

| Example | Shows |
|---|---|
| `hello` | `print` |
| `fibonacci` | recursion, loops, tuple assignment |
| `fizzbuzz` | `if`/`elif`/`else`, `range(a, b)` |
| `primes` | `while`, `bool` results |
| `collatz` | `match`, `//` |
| `errors` | errors as values, multiple results, `is not None` |
