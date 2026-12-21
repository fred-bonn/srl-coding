# List Comprehensions

In the last lesson we imported the `math` module.
A loop that builds a list is so common that Python has a shorter way to write it: the *list comprehension*.

## Example

Here a loop collects the length of every word in a list:

```python
words: list[str] = ["pear", "fig", "apple"]
lengths: list[int] = []
for word in words:
    lengths.append(len(word))
print(lengths)
```

Output:

```
[4, 3, 5]
```

A list comprehension writes the same thing as a single expression:

```python
words: list[str] = ["pear", "fig", "apple"]
lengths: list[int] = [len(word) for word in words]
print(lengths)
```

Output:

```
[4, 3, 5]
```

The part after `for` is the header of a `for` loop, and it is read the same way.
The expression in front of it is calculated once per iteration and becomes one item of the new list.
Read the whole comprehension as "the list of `len(word)`, for each `word` in `words`".

## Filtering

An `if` at the end keeps only some of the values:

```python
numbers: list[int] = [4, 7, 1, 9, 2]
big: list[int] = [number for number in numbers if number > 3]
print(big)
```

Output:

```
[4, 7, 9]
```

The expression is only calculated for the values whose condition is `True`.

## When to Use One

A comprehension suits short, simple loops that build a list.
As soon as its expression or condition becomes hard to read, the longer `for` loop is the better choice.
