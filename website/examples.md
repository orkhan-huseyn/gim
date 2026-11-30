---
outline: [2, 3]
---

# Examples

Each example is one program from the
[examples folder](https://github.com/orkhan-huseyn/pun/tree/main/examples).
The tests run every one of them and check its output. Run one with:

```sh
pun run examples/fibonacci.pun
```

## Basics

### Hello

`print`.

::: code-group

<<< ../examples/hello.pun [Pun]

<<< ./go/hello.go [Go]

:::

### Fibonacci

Recursion, loops and tuple assignment.

::: code-group

<<< ../examples/fibonacci.pun [Pun]

<<< ./go/fibonacci.go [Go]

:::

### FizzBuzz

`if` / `elif` / `else` and `range(a, b)`.

::: code-group

<<< ../examples/fizzbuzz.pun [Pun]

<<< ./go/fizzbuzz.go [Go]

:::

### Primes

`while` and `bool` results.

::: code-group

<<< ../examples/primes.pun [Pun]

<<< ./go/primes.go [Go]

:::

### Collatz

`switch` and integer division.

::: code-group

<<< ../examples/collatz.pun [Pun]

<<< ./go/collatz.go [Go]

:::

## Data

### Collections

Slices, dicts, sets and arrays, typed literals, and `in`.

::: code-group

<<< ../examples/collections.pun [Pun]

<<< ./go/collections.go [Go]

:::

### Comprehensions

Slice and dict comprehensions, `enumerate` and f-strings.

::: code-group

<<< ../examples/comprehensions.pun [Pun]

<<< ./go/comprehensions.go [Go]

:::

### Structs

Structs, methods, `ref` and `deref`, and `String()`.

::: code-group

<<< ../examples/structs.pun [Pun]

<<< ./go/structs.go [Go]

:::

### Linked list

`ref` pointers, `nil` and pointer receivers.

::: code-group

<<< ../examples/linkedlist.pun [Pun]

<<< ./go/linkedlist.go [Go]

:::

### Types from the target

Literals and generic calls typed by their target, and `array([...])`.

::: code-group

<<< ../examples/targets.pun [Pun]

<<< ./go/targets.go [Go]

:::

## Types

### Shapes

Interfaces, embedding, `type` declarations and `sort.Interface`.

::: code-group

<<< ../examples/shapes.pun [Pun]

<<< ./go/shapes.go [Go]

:::

### Type switches

Type switches, `as` and `as?`.

::: code-group

<<< ../examples/typeswitch.pun [Pun]

<<< ./go/typeswitch.go [Go]

:::

### Generics

Type parameters, constraints, type sets and generic structs.

::: code-group

<<< ../examples/generics.pun [Pun]

<<< ./go/generics.go [Go]

:::

### Enums

Enums and `switch` on their members.

::: code-group

<<< ../examples/enums.pun [Pun]

<<< ./go/enums.go [Go]

:::

### Go constants as enums

Typed constants of Go packages (`time`, `reflect`, `go/token`) used as
enums.

::: code-group

<<< ../examples/goenums.pun [Pun]

<<< ./go/goenums.go [Go]

:::

## Functions

### Lambdas

`x -> expr`, block lambdas and types from the target.

::: code-group

<<< ../examples/lambdas.pun [Pun]

<<< ./go/lambdas.go [Go]

:::

## Errors and concurrency

### Errors

Errors as values: `?` returns an error to the caller, `fails` handles it in place, and `is not nil` checks it the Go way.

::: code-group

<<< ../examples/errors.pun [Pun]

<<< ./go/errors.go [Go]

:::

### Concurrency

Goroutines, channels, `select`, `defer`, a mutex and a WaitGroup.

::: code-group

<<< ../examples/concurrency.pun [Pun]

<<< ./go/concurrency.go [Go]

:::

### HTTP server

Lambda handlers, JSON with struct tags and a mutex. Start it with
`PORT=8080 pun run examples/server.pun`.

::: code-group

<<< ../examples/server.pun [Pun]

<<< ./go/server.go [Go]

:::
