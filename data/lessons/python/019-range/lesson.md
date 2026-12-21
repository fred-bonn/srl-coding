# Range

In the last lesson, our `while` loops counted with a variable that we updated by hand.
Counting is so common that Python has a built-in for it: `range` describes a sequence of integers.

## Example

`range` takes the number to stop at, and describes every integer from 0 up to but not including it:

```python
print(range(4))
```

Output:

```
range(0, 4)
```

That is not very helpful: a range hands out its numbers one at a time, only when asked for them.
To see all of them at once, we pass the range to the `list` function, which collects the numbers into a list:

```python
print(list(range(4)))
```

Output:

```
[0, 1, 2, 3]
```

A list is a collection of values written in square brackets.
We will meet lists properly in lesson 026; for now the `list` function is all we need.

## Start and Stop

With two arguments, the first is the number to start at:

```python
print(list(range(2, 5)))
```

Output:

```
[2, 3, 4]
```

The stop is never part of the range, so starting and stopping at the same number gives no numbers at all:

```python
print(list(range(3, 3)))
```

Output:

```
[]
```

## Step

A third argument sets the step between the numbers:

```python
print(list(range(0, 10, 3)))
print(list(range(5, 0, -1)))
```

Output:

```
[0, 3, 6, 9]
[5, 4, 3, 2, 1]
```

A negative step counts downward, and then the start must be bigger than the stop.

## Type Hints

The starter code for this lesson ends with `-> list[int]` instead of `-> str`.
A type hint for a list is the word `list` followed by the type of its items in square brackets, so `list[int]` describes a list of integers.
