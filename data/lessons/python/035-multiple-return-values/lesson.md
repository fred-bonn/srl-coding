# Multiple Return Values

In the last lesson a parameter received a default value.
Sometimes a function should hand back more than one value: the smallest and the largest number of a list, for example.

## Example

A `return` statement can list several values separated by commas:

```python
def split_seconds(total: int) -> tuple[int, int]:
    return total // 60, total % 60


minutes: int
seconds: int
minutes, seconds = split_seconds(125)
print(minutes)
print(seconds)
```

Output:

```
2
5
```

The function returns a single value, a tuple, just as its return hint says.
The caller unpacks that tuple into two variables, exactly as in lesson 029.
There is no special kind of "multiple values": a function always returns one value, and a tuple is a convenient value to return when there are several results.

If only one of the values is needed, the result can be indexed like any other tuple: `split_seconds(125)[0]` evaluates to 2.

## Min and Max

Python's built-in `min` and `max` functions give the smallest and the largest value of a collection:

```python
numbers: list[float] = [3.0, 1.5, 2.0]
print(min(numbers))
print(max(numbers))
```

Output:

```
1.5
3.0
```

A function that should return both hands them back as a pair: `return min(numbers), max(numbers)`.
