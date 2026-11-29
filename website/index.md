---
layout: page
pageClass: home
sidebar: false
title: Go, made readable
---

<div class="wrap hero">
<div class="hero-text">

<span class="badge">Early development · v0.1 in progress</span>

# Go, made <em>readable.</em>

Pun has the semantics of Go: goroutines, channels, garbage collection,
interfaces and generics. It has a clean, indentation-based syntax, and it
compiles to Go.

<div class="actions">
<a class="button brand" href="./start">Get started</a>
<a class="button" href="./learn">Take the syntax tour</a>
</div>

</div>
<div class="window">
<div class="window-bar">main.pun</div>

```
struct User:
    Name: str
    Age: int

func main():
    users := [User("Ann", 31), User("Bob", 17)]
    adults := [u.Name for u in users if u.Age >= 18]

    done := make(Channel[str])
    go func():
        sleep(0.5)
        done <- f"hello, {adults[0]}"
    print(<-done)          # hello, Ann
```

</div>
</div>

<div class="band">
<section class="wrap">

## Same Go. Less noise.

<div class="cards">
<div class="card">

### Go's semantics

Goroutines, channels, garbage collection, interfaces and generics work as
in Go. No inheritance, no exceptions, no surprises.

</div>
<div class="card">

### Readable syntax

Indentation blocks, `and` / `or` / `not`, lambdas, comprehensions, enums
and f-strings. Each construct has one clear form.

</div>
<div class="card">

### The speed of Go

Pun writes Go and the Go toolchain builds it. Your program is a native
binary with the Go runtime and no extra layer.

</div>
<div class="card">

### Every Go package

Pun code imports any Go package. Go code imports any Pun package. `.go`
files can live in a Pun package.

</div>
</div>

</section>
</div>

<section class="wrap">
<div class="intro">

## You can always read the Go

The `pun` compiler writes plain, readable Go, then runs the Go toolchain.
Errors and stack traces point to lines in your `.pun` files.

</div>
<div class="compare">
<div>
<div class="label">YOU WRITE · rect.pun</div>

```
struct Rect:
    Width, Height: float64

func (r: Rect) Area() -> float64:
    return r.Width * r.Height

func (r: ref Rect) Scale(f: float64):
    r.Width *= f
    r.Height *= f
```

</div>
<div>
<div class="label">PUN GENERATES · rect.go</div>

```go
type Rect struct {
	Width, Height float64
}

func (r Rect) Area() float64 {
	return r.Width * r.Height
}

func (r *Rect) Scale(f float64) {
	r.Width *= f
	r.Height *= f
}
```

</div>
</div>
<div class="pipeline">
<code>main.pun</code> → <code>pun build</code> → <code>Go source</code> → <code>go build</code> → <code>native binary</code>
</div>
</section>

<div class="wrap">
<div class="cta">
<div>

## Write your first Pun program

You need Go 1.23 or later. The rest takes one command.

</div>
<div>

```sh
go install github.com/orkhan-huseyn/pun/cmd/pun@latest
```

<a class="button yellow" href="./start">Read the guide</a>

</div>
</div>
</div>
