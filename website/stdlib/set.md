# Set

`set[T]` holds unique values of type `T`. It is a built-in type, like
`slice[T]` and `dict[K, V]`. A Pun set is a Go `map[T]struct{}`, so Go code can
use a Pun set, and Pun code can use a Go `map[T]struct{}` as a set.

`T` must be comparable, the same rule as for a Go map key. A set needs no
import.

## Make a set

```
fruits := {"apple", "pear"}                     # a set literal
empty := set[int]()                             # an empty set
letters := set(["a", "b", "a"])                 # from a slice: {"a", "b"}
active := {u.Name for u in users if u.Active}   # a set comprehension
```

`set(xs)` takes a slice, an array, a dict (its keys), a channel or an
`iter.Seq[T]`.

`{}` is an empty dict, not an empty set. Write `set[T]()` for an empty set.
`var s: set[int]` is a nil set, as a nil Go map: `s.add(1)` on it panics.

## Add, remove and check

```
fruits.add("plum")
fruits.remove("pear")
fruits.remove("kiwi")    # not in the set: does nothing

if "plum" in fruits:
    print("we have plums")
if "pear" not in fruits:
    print("no pears")

count := len(fruits)
```

## Loop over a set

```
for name in active:
    print(name)
```

A set has no order. A loop gives the values in a random order, as for a Go map.
To get a fixed order, copy the values to a slice and sort it:

```
import sort

func sortedNames(s: set[str]) -> slice[str]:
    names := slice[str]()
    for name in s:
        names = append(names, name)
    sort.Strings(names)
    return names
```

## Combine sets

`union`, `intersection` and `difference` make a new set. They do not change
`a` or `b`.

```
a := {1, 2, 3}
b := {2, 3, 4}

both := a.union(b)               # {1, 2, 3, 4}
shared := a.intersection(b)      # {2, 3}
onlyInA := a.difference(b)       # {1}
```

## Compare sets

```
print({2, 3}.issubset(a))    # true: every value of {2, 3} is in a
print(a.issuperset({1}))     # true
print(a.equal({3, 2, 1}))    # true: the same values
```

`==` does not work on sets, as on Go maps. Use `equal`.

## Change a set in place

```
c := a.copy()    # a new set with the same values
c.update(b)      # add every value of b to c
c.clear()        # remove every value
```

## Methods

| Method | Result | What it does |
|---|---|---|
| `s.add(x)` | | Adds `x`. |
| `s.remove(x)` | | Removes `x`. Does nothing if `x` is not in `s`. |
| `s.update(t)` | | Adds every value of `t`. |
| `s.clear()` | | Removes every value. |
| `s.copy()` | `set[T]` | A new set with the same values. |
| `s.union(t)` | `set[T]` | Values in `s` or in `t`. |
| `s.intersection(t)` | `set[T]` | Values in `s` and in `t`. |
| `s.difference(t)` | `set[T]` | Values in `s` but not in `t`. |
| `s.issubset(t)` | `bool` | Every value of `s` is in `t`. |
| `s.issuperset(t)` | `bool` | Every value of `t` is in `s`. |
| `s.equal(t)` | `bool` | `s` and `t` have the same values. |

## Example

```
import strings

# The words of text, each once, in the order they first appear.
func uniqueWords(text: str) -> slice[str]:
    seen := set[str]()
    words := slice[str]()
    for w in strings.Fields(text):
        if w in seen:
            continue
        seen.add(w)
        words = append(words, w)
    return words

func main():
    print(uniqueWords("go go pun go"))   # [go pun]
```

## What it compiles to

| Pun | Go |
|---|---|
| `s := {"a", "b"}` | `s := map[string]struct{}{"a": {}, "b": {}}` |
| `s := set[str]()` | `s := map[string]struct{}{}` |
| `s.add(x)` | `s[x] = struct{}{}` |
| `s.remove(x)` | `delete(s, x)` |
| `if x in s:` | `if _, ok := s[x]; ok {` |
| `len(s)`, `for x in s:` | `len(s)`, `for x := range s {` |

A set is not safe to use from several goroutines at once, as a Go map.
