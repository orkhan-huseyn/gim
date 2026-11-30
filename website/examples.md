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

<<< ../examples/hello.pun

### Fibonacci

Recursion, loops and tuple assignment.

<<< ../examples/fibonacci.pun

### FizzBuzz

`if` / `elif` / `else` and `range(a, b)`.

<<< ../examples/fizzbuzz.pun

### Primes

`while` and `bool` results.

<<< ../examples/primes.pun

### Collatz

`switch` and integer division.

<<< ../examples/collatz.pun

## Data

### Collections

Slices, dicts and arrays, and typed literals.

<<< ../examples/collections.pun

### Comprehensions

Slice and dict comprehensions, `enumerate` and f-strings.

<<< ../examples/comprehensions.pun

### Structs

Structs, methods, `ref` and `deref`, and `String()`.

<<< ../examples/structs.pun

### Linked list

`ref` pointers, `nil` and pointer receivers.

<<< ../examples/linkedlist.pun

### Types from the target

Literals and generic calls typed by their target, and `array([...])`.

<<< ../examples/targets.pun

## Types

### Shapes

Interfaces, embedding, `type` declarations and `sort.Interface`.

<<< ../examples/shapes.pun

### Type switches

Type switches, `as` and `as?`.

<<< ../examples/typeswitch.pun

### Generics

Type parameters, constraints, type sets and generic structs.

<<< ../examples/generics.pun

### Enums

Enums and `switch` on their members.

<<< ../examples/enums.pun

### Go constants as enums

Typed constants of Go packages (`time`, `reflect`, `go/token`) used as
enums.

<<< ../examples/goenums.pun

## Functions

### Lambdas

`x -> expr`, block lambdas and types from the target.

<<< ../examples/lambdas.pun

## Errors and concurrency

### Errors

Errors as values: `?` returns an error to the caller, `fails` handles it in place, and `is not nil` checks it the Go way.

<<< ../examples/errors.pun

### Concurrency

Goroutines, channels, `select`, `defer`, a mutex and a WaitGroup.

<<< ../examples/concurrency.pun

### HTTP server

Lambda handlers, JSON with struct tags and a mutex. Start it with
`PORT=8080 pun run examples/server.pun`.

<<< ../examples/server.pun
