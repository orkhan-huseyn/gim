# Dict

`dict[K, V]` maps keys of type `K` to values of type `V`. It is a Go map,
`map[K]V`, so it works with every Go function that takes a map, such as the
ones in Go's `maps` package.

`K` must be comparable, the same rule as for a Go map key.

## Make a dict

```
ages := {"ann": 31, "bob": 25}       # dict[str, int]
counts := dict[str, int]()           # an empty dict
var byName: dict[str, User] = {"ann": User("ann", 31)}
```

`{}` is an empty dict when its target has a type. `x := {}` is an error: write
`dict[K, V]()`.

`var d: dict[str, int]` is a nil dict, as a nil Go map. Reading it works, but
writing to it panics. Use `dict[K, V]()` or a literal.

## Read, write and delete

```
ages["eve"] = 40
a := ages["ann"]         # 31
z := ages["zed"]         # 0: a missing key gives the zero value

age, ok := ages["zed"]   # 0 false
if not ok:
    print("no zed")

delete(ages, "bob")      # does nothing if the key is missing
n := len(ages)
```

Add to a value in place:

```
for w in ["a", "b", "a"]:
    counts[w] += 1       # {"a": 2, "b": 1}
```

## Check for a key

```
if "ann" in ages:
    print("ann is here")
if "bob" not in ages:
    print("bob is gone")
```

## Loop over a dict

```
for name in ages:                # the keys
    print(name)

for name, age in ages.items():   # keys and values
    print(f"{name}: {age}")
```

A dict has no order. A loop gives the keys in a random order, as for a Go map.
To get a fixed order, copy the keys to a slice and sort it:

```
import sort

names := slice[str]()
for name in ages:
    names = append(names, name)
sort.Strings(names)
```

## Comprehensions

A comprehension builds a new dict.

```
doubled := {k: v * 2 for k, v in ages.items()}
lengths := {w: len(w) for w in ["go", "pun"]}   # {"go": 2, "pun": 3}
```

## What it compiles to

| Pun | Go |
|---|---|
| `dict[str, int]` | `map[string]int` |
| `{"ann": 31}` | `map[string]int{"ann": 31}` |
| `dict[str, int]()` | `map[string]int{}` |
| `for k in d:` | `for k := range d {` |
| `for k, v in d.items():` | `for k, v := range d {` |
| `if k in d:` | `if _, ok := d[k]; ok {` |
| `{k: v * 2 for k, v in d.items()}` | A loop that fills a new map |
