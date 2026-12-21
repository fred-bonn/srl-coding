# String Indexing

In the last lesson we built a table from numbers.
A string has more to it than we have used so far: it is a sequence of characters, and we can pick out single characters.

## Length

The `len` function gives the number of characters in a string:

```python
word: str = "Python"
print(len(word))
```

Output:

```
6
```

We already relied on `len` in the helper function of lesson 013.

## Indexing

Square brackets after a string pick out one character by its position, which is called its *index*:

```python
word: str = "Python"
print(word[0])
print(word[1])
print(word[5])
```

Output:

```
P
y
n
```

Counting starts at 0, so the last character of a six-letter word has the index 5.
An index past the end, such as `word[6]`, is an error; we will learn how to deal with errors in lesson 037.

## Negative Indices

A negative index counts from the end instead:

```python
word: str = "Python"
print(word[-1])
print(word[-2])
```

Output:

```
n
o
```

`word[-1]` is the last character, which is handy when we do not know the length.

## Immutable Strings

The characters of a string cannot be replaced: `word[0] = "J"` is an error.
A string is *immutable*, so every operation on it produces a new string instead of changing the old one.
