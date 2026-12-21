# Nested Loops

In the last lesson, `break` ended a loop early.
The body of a loop is ordinary code, so it can contain another loop.

## Example

```python
for row in range(1, 4):
    for column in range(1, 4):
        print(row, column)
```

Output:

```
1 1
1 2
1 3
2 1
2 2
2 3
3 1
3 2
3 3
```

For every single iteration of the outer loop, the inner loop runs from start to finish.
Three rows with three columns each give nine iterations in total.
A `break` only leaves the loop it is written in, so inside the inner loop it would not stop the outer one.

## Width

A table lines up when every number takes the same amount of space.
In lesson 013 a format specifier set the width of a number with decimals, as in `{price:6.2f}`.
An integer has no decimal part, so its format specifier is the width alone:

```python
print(f"{1 * 1:4}{1 * 2:4}")
print(f"{2 * 1:4}{2 * 2:4}")
```

Output:

```
   1   2
   2   4
```

Every product is right-aligned in a width of 4, with spaces filling the gap on the left.

## Building a Table

Now the two loops and the width come together.
The inner loop builds one row, and the outer loop prints the rows one below the other:

```python
for row in range(1, 3):
    line: str = ""
    for column in range(1, 3):
        line += f"{row * column:4}"
    print(line)
```

Output:

```
   1   2
   2   4
```

The row starts out as an empty string, and every iteration of the inner loop appends one product to it.
In the assignment the table is not printed but returned as one string, which we build in the same way: append each finished row to it, followed by a newline character `\n` as in lesson 013.
