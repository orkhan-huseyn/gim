# Slice

`slice[T]` is a list of values of type `T` that can grow. It is a Go slice,
`[]T`, so it works with every Go function that takes a slice, such as the
ones in Go's `slices` and `sort` packages.

## Make a slice

```
nums := [3, 1, 4, 1, 5]          # slice[int]: the type comes from the values
empty := slice[str]()            # an empty slice
buf := make(slice[int], 3)       # three zeros: [0 0 0]
var names: slice[str]            # a nil slice: no values yet
var xs: slice[float64] = [1, 2]  # the values take the type of the target
grid := [[1, 2], [3, 4]]         # slice[slice[int]]
```

`x := []` is an error: an empty literal needs a type. Write `slice[T]()`, or
give the target a type.

## Read and change values

```
first := nums[0]
last := nums[len(nums) - 1]
nums[0] = 7

part := nums[1:3]    # values 1 and 2; shares memory with nums
head := nums[:2]
tail := nums[3:]
```

As in Go, an index out of range panics, and a negative index is not valid.

## Grow a slice

```
nums = append(nums, 9)
nums = append(nums, 2, 6)

more := [5, 3]
nums = append(nums, *more)   # all values of more

n := copy(buf, nums)         # copies min(len(buf), len(nums)) values
```

`append` returns the new slice. Always assign the result.

## Loop over a slice

```
for v in nums:
    print(v)

for i, v in enumerate(nums):
    print(i, v)

for i in range(3):       # 0, 1, 2
    print(nums[i])

for i in range(0, len(nums), 2):          # every second index
    print(nums[i])

for i in range(len(nums) - 1, -1, -1):    # last to first
    print(nums[i])
```

`range(a, b, step)` adds `step` each time. The step is a whole number
constant and not 0. With a negative step, the loop counts down while the
index is greater than `b`.

## Check for a value

```
if 4 in nums:
    print("found 4")
if 8 not in nums:
    print("no 8")
```

`x in xs` is Go's `slices.Contains(xs, x)`.

## Comprehensions

A comprehension builds a new slice from another one.

```
squares := [x * x for x in nums]
odd := [x for x in nums if x % 2 == 1]
```

## Sort and search

Use Go's `slices` and `sort` packages.

```
import slices, sort

struct User:
    Name: str
    Age: int

func main():
    nums := [3, 1, 4]
    slices.Sort(nums)              # [1 3 4]
    i := slices.Index(nums, 4)     # 2

    users := [User("ann", 31), User("bob", 25)]
    sort.Slice(users, (i, j) -> users[i].Age < users[j].Age)
    print(users[0].Name)           # bob
```

## What it compiles to

| Pun | Go |
|---|---|
| `slice[int]` | `[]int` |
| `[1, 2, 3]` | `[]int{1, 2, 3}` |
| `slice[str]()` | `[]string{}` |
| `append(xs, *ys)` | `append(xs, ys...)` |
| `for i, v in enumerate(xs):` | `for i, v := range xs {` |
| `for i in range(3):` | `for i := range 3 {` |
| `for i in range(0, n, 2):` | `for i := 0; i < n; i += 2 {` |
| `for i in range(n - 1, -1, -1):` | `for i := n - 1; i > -1; i -= 1 {` |
| `x in xs` | `slices.Contains(xs, x)` |
| `[x * x for x in xs]` | A loop that appends to a new slice |

## Arrays

`array[T, N]` is a Go array, `[N]T`: a fixed number of values.
`array([1, 2, 3])` counts the values for you.

```
a := array([4, 5, 6])          # [...]int{4, 5, 6}
var b: array[int, 3]           # [0 0 0]
print(len(a), 5 in a)
```
