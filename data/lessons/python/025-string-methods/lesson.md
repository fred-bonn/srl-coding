# String Methods

In the last lesson, slices cut strings into pieces.
Strings also come with *methods*: functions that belong to a value and are called with a dot.

## Example

```python
word: str = "Python"
print(word.upper())
```

Output:

```
PYTHON
```

A method call has the form `value.method()`: the method `upper` belongs to strings, and `word.upper()` calls it on that string.
Like every operation on a string, it evaluates to a new string and leaves the original unchanged:

```python
word: str = "Python"
print(word)
print(word.lower())
```

Output:

```
Python
python
```

## Strip

`strip` removes whitespace, such as spaces, tabs, and newlines, from both ends of a string:

```python
name: str = "  Ada  "
print(f"[{name.strip()}]")
```

Output:

```
[Ada]
```

The brackets show that the spaces are gone.

## Chaining

Because every method hands back a string, another method can be called on that result right away:

```python
raw: str = "  AdA Lovelace  "
print(raw.strip().lower())
```

Output:

```
ada lovelace
```

The calls run from left to right: first `strip`, then `lower` on the string it returned.

## Replace

`replace` swaps every occurrence of one piece of text for another:

```python
print("Hello, World!".replace("World", "Python"))
```

Output:

```
Hello, Python!
```

## Split and Join

`split` cuts a string into a list of pieces:

```python
words: list[str] = "one two three".split()
print(words)
```

Output:

```
['one', 'two', 'three']
```

Without arguments, `split` cuts at whitespace and ignores runs of it.
The type hint `list[str]` describes a list of strings; lists get a lesson of their own next.
The reverse of `split` is `join`, called on the string that goes between the pieces:

```python
print("-".join(["one", "two", "three"]))
```

Output:

```
one-two-three
```

Strings have many more methods; the full list is in [the documentation](https://docs.python.org/3/library/stdtypes.html#string-methods).
