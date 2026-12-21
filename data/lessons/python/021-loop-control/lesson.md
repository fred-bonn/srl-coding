# Loop Control

In the last lesson, a `for` loop always ran through every value of its sequence.
Sometimes we want to stop early or skip a value.
Two statements inside a loop do exactly that: `break` and `continue`.

## Break

`break` leaves the loop immediately:

```python
for number in range(10):
    if number == 3:
        break
    print(number)
```

Output:

```
0
1
2
```

The range holds ten numbers, but the loop ends after three iterations.
When `number` is 3, the `break` runs and the program continues after the loop.

A common use is a search that should stop at the first hit.
Here we print squares until one of them grows too big:

```python
for number in range(1, 20):
    square: int = number * number
    if square > 50:
        break
    print(square)
```

Output:

```
1
4
9
16
25
36
49
```

## Continue

`continue` skips the rest of the current iteration and moves on to the next value:

```python
for number in range(5):
    if number == 2:
        continue
    print(number)
```

Output:

```
0
1
3
4
```

The loop still runs five times; only the printing is skipped for the value 2.

Both statements work in `while` loops as well.
