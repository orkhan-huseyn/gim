# Syntax tour

If you know Go, you already know how Pun programs behave. This page shows
how to write them.

## Variables and types

`:=` declares a variable. `=` only changes a value. Comments start with `#`.

```
count := 10                 # int
var name: str               # zero value ""
var x, y: float64
const MaxUsers = 100

ok := true
letter := 'a'               # char (Go's rune)
path := `C:\temp`           # raw string
type Celsius float64
```

Built-in types: `int`, `float64`, `bool`, `str`, `char`, `byte`,
`slice[T]`, `array[T, N]`, `dict[K, V]`, `set[T]`. Names that start with an uppercase
letter are public, as in Go.

## Functions

`->` shows the result type. Parameters with the same type can share it.

```
func add(a, b: int) -> int:
    return a + b

func divmod(a, b: int) -> (int, int):
    return a / b, a % b

func sum(*nums: int) -> int:     # variadic
    total := 0
    for n in nums:
        total += n
    return total

q, r := divmod(17, 5)
print(sum(*[1, 2, 3]))
```

## Control flow

```
if age >= 18 and not banned:
    print("welcome")
elif age >= 13:
    print("ask a parent")
else:
    print("too young")

for i in range(3):              # 0, 1, 2
    print(i)

for i in range(10, 0, -3):      # 10, 7, 4, 1
    print(i)

while n > 1:
    n = n / 2

switch day:
    case 6 | 7:
        print("weekend")
    default:
        print("weekday")
```

## Slices, dicts and sets

`slice[T]` is a Go slice. `dict[K, V]` is a Go map. `set[T]` is a Go
`map[T]struct{}`. Comprehensions become plain Go loops.

```
nums := [3, 1, 4, 1, 5]
nums = append(nums, 9)
firstTwo := nums[0:2]

ages := {"ann": 31, "bob": 25}
ages["eve"] = 40
for name, age in ages.items():
    print(f"{name}: {age}")

squares := [x * x for x in nums if x % 2 == 1]
doubled := {k: v * 2 for k, v in ages.items()}

seen := {"ann", "bob"}
seen.add("eve")
if "ann" in seen:
    print("ann was here")
if 3 in nums and "pun" in "hello pun":
    print("in works on slices, arrays and strings too")

for i, v in enumerate(nums):
    print(i, v)
```

## Structs and methods

A method has a receiver, as in Go. `ref T` is a pointer. Pun has no hidden
pointers: you write `ref` and `deref`.

```
struct Point:
    X, Y: int

func (p: Point) String() -> str:
    return f"({p.X}, {p.Y})"

func (p: ref Point) Move(dx, dy: int):
    p.X += dx
    p.Y += dy

p := Point(X=1, Y=2)
p.Move(2, 2)
print(p)                     # (3, 4)

ptr := ref p
if ptr is not nil:
    print(deref ptr)

struct Dog(Animal):          # embeds Animal
    Breed: str
```

## Interfaces and generics

A type implements an interface when it has the methods. You do not declare
it. `[T]` means `[T any]`.

```
interface Shape:
    func Area() -> float64

interface Number:
    int | float64

func Max[T: cmp.Ordered](a, b: T) -> T:
    if a > b:
        return a
    return b

switch type(shape) as s:
    case Rect:
        print("rect", s.Width)
    case nil:
        print("no shape")

r, ok := shape as? Rect
```

## Enums

An enum becomes typed Go constants. Pun adds `String()` and `values()` for
you.

```
enum Color:
    Red
    Green
    Blue

c := Color.Green
print(c)                     # Green
for col in Color.values():
    print(col)
```

## Lambdas

A lambda takes its types from where you use it. When `->` ends a line, an
indented block follows.

```
import fmt, slices, net.http as http

slices.SortFunc(users, (a, b) -> a.Age - b.Age)
double := (x: int) -> x * 2

http.HandleFunc("/hello", (w, r) ->
    name := r.URL.Query().Get("name")
    fmt.Fprint(w, f"hello, {name}")
)
```

## Errors

Errors are values, as in Go. `?` after a call returns the error to the
caller, with zero values for the other results. An expression after `?`
is returned instead; in it, `err` is the error of the call. An e-string
makes an error and wraps any `error` value in it.

```
import os

func loadConfig(path: str) -> (slice[byte], error):
    data := os.ReadFile(path)? e"read config {path}: {err}"
    return data, nil
```

`fails` handles the error where it happens, and the function goes on:

```
for path in paths:
    if os.Remove(path) fails as err:
        print("skip:", err)
        continue
    print("removed", path)
```

The Go form works too: `data, err := os.ReadFile(path)`, then
`if err is not nil:`.

## Goroutines and channels

The Go scheduler runs your goroutines. Channels use Go's arrows.

```
func worker(jobs: ReceiveChannel[int], out: SendChannel[int]):
    for j in jobs:
        out <- j * j

jobs := make(Channel[int], 10)
results := make(Channel[int])

go worker(jobs, results)
jobs <- 4
print(<-results)              # 16

select:
    case v := <-results:
        print(v)
    case <-time.After(time.Second):
        print("timeout")
```

## Go to Pun reference

| Go | Pun |
| --- | --- |
| `func f(a int) int { }` | `func f(a: int) -> int:` |
| `string`, `rune` | `str`, `char` |
| `[]T`, `map[K]V` | `slice[T]`, `dict[K, V]` |
| `map[T]struct{}` as a set | `set[T]` |
| `strings.Contains(s, x)`, `slices.Contains(xs, x)` | `x in s`, `x in xs` |
| `*T`, `&x`, `*p` | `ref T`, `ref x`, `deref p` |
| `p == nil` | `p is nil` |
| `&&` `\|\|` `!` | `and` `or` `not` |
| `else if` | `elif` |
| `for cond { }` | `while cond:` |
| `chan T` | `Channel[T]` |
| `x.(T)` | `x as T` |
| `const ( A = iota … )` | `enum T:` |
| `fmt.Sprintf` / `fmt.Errorf` | `f"…"` / `e"…"` |
| `fmt.Println` | `print` |
| `x, err := f()` + `if err != nil { return …, err }` | `x := f()?` |
| `if err := f(); err != nil {` | `if f() fails as err:` |
