# Str and char

`str` is a Go `string`: text in UTF-8 that you cannot change. `char` is a Go
`rune`: one Unicode character. Use Go's `strings`, `strconv` and `unicode`
packages to work with them.

## Strings

```
name := "pun"
greeting := "hello " + name
quote := "she said \"hi\"\n"      # Go escape sequences
raw := `C:\files\pun
a second line`                    # raw: no escapes, can span lines
```

`"..."` is on one line. A backtick string is raw: `\` is a plain character,
and the string can span lines.

## Characters

```
c := 'a'                 # char
var e: char = 'é'
print(str(c), str(e))    # a é
print(c)                 # 97: a char is a number, as in Go
```

## Length, index and slices

```
s := "héllo"
print(len(s))     # 6: the number of bytes, not characters
print(s[0])       # 104: a byte
print(s[1:3])     # é: a slice of bytes
```

A loop over a `str` gives characters. With `enumerate`, the index is the
byte position of each character.

```
for ch in "hé":
    print(str(ch))       # h, then é

for i, ch in enumerate("hé"):
    print(i, str(ch))    # 0 h, then 1 é
```

## Check for text

```
if "ll" in s:
    print("has ll")
if 'z' not in s:
    print("no z")
```

`"ll" in s` is Go's `strings.Contains(s, "ll")`. `'z' in s` is
`strings.ContainsRune(s, 'z')`.

## f-strings

An f-string puts values into text. Write the value in `{...}`. After a `:`,
add a Go format verb without `%`.

```
pi := 3.14159
print(f"hi {name}, {len(name)} letters")   # hi pun, 3 letters
print(f"pi is {pi:.2f}")                   # pi is 3.14
print(f"[{42:5d}] {name:q}")               # [   42] "pun"
```

An f-string is Go's `fmt.Sprintf`. The expression in `{...}` cannot contain
`"`.

## e-strings

An e-string makes an error, with the same rules as an f-string. An `error`
value in it is wrapped, so `errors.Is` and `errors.As` still find it.

```
import os

func load(path: str) -> error:
    _, err := os.ReadFile(path)
    if err is not nil:
        return e"load {path}: {err}"
    return nil
```

`e"load {path}: {err}"` is `fmt.Errorf("load %v: %w", path, err)`. Without
values, `e"not found"` is `errors.New("not found")`.

## Convert

```
import strconv

print(str(c))                   # a: char to str
print(slice[byte]("hi"))        # [104 105]
print(slice[char]("hé"))        # [104 233]
print(str(slice[char]("hé")))   # hé
print(strconv.Itoa(65))         # 65
print(f"{65}")                  # 65
```

`str(65)` is `"A"`, not `"65"`: as in Go, it makes the character with that
number. Use `strconv.Itoa` or an f-string for digits.

## Common functions

These come from Go's `strings` package:

```
import strings

print(strings.ToUpper("pun"))            # PUN
print(strings.Split("a,b", ","))         # [a b]
print(strings.TrimSpace("  pun  "))      # pun
print(strings.HasPrefix("pun", "pu"))    # true
print(strings.Join(["a", "b"], "-"))     # a-b
```

## What it compiles to

| Pun | Go |
|---|---|
| `str`, `char` | `string`, `rune` |
| `f"{x} and {y:.2f}"` | `fmt.Sprintf("%v and %.2f", x, y)` |
| `e"load {path}: {err}"` | `fmt.Errorf("load %v: %w", path, err)` |
| `"ll" in s` | `strings.Contains(s, "ll")` |
| `'z' in s` | `strings.ContainsRune(s, 'z')` |
