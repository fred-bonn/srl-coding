# String Slicing

In the last lesson we picked single characters out of a string by index.
A *slice* picks out a whole run of characters instead.

## Example

```python
word: str = "Python"
print(word[0:2])
print(word[2:5])
```

Output:

```
Py
tho
```

A slice is written `[start:stop]`: it begins at the index `start` and stops just before the index `stop`.
That is exactly how `range(start, stop)` from lesson 019 counts, with the stop left out.

## Default Bounds

Leaving out a bound lets the slice run to that end of the string:

```python
word: str = "Python"
print(word[:2])
print(word[4:])
print(word[:])
```

Output:

```
Py
on
Python
```

## Negative Bounds

Negative indices work as bounds too:

```python
word: str = "Python"
print(word[-3:])
print(word[:-2])
```

Output:

```
hon
Pyth
```

Bounds that reach past the ends of the string are simply cut off, so a slice never fails because of its bounds.
For example, `"a"[1:-1]` evaluates to the empty string.

## Step

A third number sets the step, again as with `range`:

```python
word: str = "Python"
print(word[::2])
print(word[::-1])
```

Output:

```
Pto
nohtyP
```

A step of -1 walks through the string backward, which reverses it.

## New Strings

A slice evaluates to a new string, and the original stays as it was, since strings are immutable (lesson 023).
