# While

In the last lesson, an `if` ran its block once, or not at all.
A `while` loop runs its block again and again, as long as its condition stays `True`.

## Example

```python
count: int = 3
while count > 0:
    print(count)
    count = count - 1
print("Liftoff")
```

Output:

```
3
2
1
Liftoff
```

Before every run of the block, Python evaluates the condition.
It is `True` while `count` is 3, 2, or 1, so the block runs three times.
Each run of the block is called an *iteration*.
In the third iteration `count` becomes 0, the condition is `False`, and the program continues after the loop.

The body of a loop must eventually make the condition `False`.
If it never does, the loop runs forever, which is called an *infinite loop*.

## Augmented Assignment

Changing a variable based on its current value is so common that Python has a shorthand for it:

```python
count: int = 3
count -= 1
print(count)
count += 10
print(count)
```

Output:

```
2
12
```

`count += 10` means the same as `count = count + 10`, and `-=` works the same way with subtraction.
There is one for every arithmetic operator, such as `*=`, `/=`, `//=`, and `%=`.
With it, the countdown above updates its counter with `count -= 1`.

## Counting Iterations

A loop often counts something, and the result is read after the loop:

```python
value: int = 1
steps: int = 0
while value < 100:
    value *= 2
    steps += 1
print(value)
print(steps)
```

Output:

```
128
7
```

The loop doubles `value` until it reaches 100 or more, and `steps` counts how many doublings that took.

## Zero Iterations

When the condition is `False` from the start, the body never runs at all:

```python
count: int = 0
while count > 0:
    print("This line never runs")
print("Done")
```

Output:

```
Done
```
