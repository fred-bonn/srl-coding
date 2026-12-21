# If

In the last lesson we combined booleans with `and`, `or`, and `not`.
A boolean becomes powerful once it decides what a program does next.
The `if` statement runs a block of code only when a condition is `True`.

## Example

```python
age: int = 15
if age >= 18:
    print("You may vote")
print("Done")
```

Output:

```
Done
```

The condition `age >= 18` evaluates to `False`, so Python skips the indented block underneath the `if`.
The last line is not indented, so it does not belong to the `if` and runs as usual.
Like a function body in lesson 011, the block is marked by indentation: every indented line directly below the `if` belongs to it, and the first line without indentation ends it.

With a different value, the block runs:

```python
age: int = 20
if age >= 18:
    print("You may vote")
print("Done")
```

Output:

```
You may vote
Done
```

The condition may be any expression, and truthiness from lesson 006 applies: an empty string, for example, counts as `False`.

## Else

An `else` clause adds a block that runs only when the condition is `False`:

```python
age: int = 15
if age >= 18:
    print("You may vote")
else:
    print("You may not vote")
```

Output:

```
You may not vote
```

Exactly one of the two blocks runs, never both and never neither.

## Elif

`elif` is short for "else if": it checks a further condition when the ones before it were `False`.
A chain of `if`, `elif`, and `else` picks the first condition that holds:

```python
def ticket_price(age: int) -> int:
    if age < 6:
        return 0
    elif age < 18:
        return 5
    else:
        return 10


print(ticket_price(4))
print(ticket_price(12))
print(ticket_price(30))
```

Output:

```
0
5
10
```

For `ticket_price(12)`, the first condition is `False`, so Python checks the next one, which is `True`.
The conditions are checked from top to bottom, so they must go from the most restrictive to the least.
Had we tested `age < 18` first, a four-year-old would pay 5.

## Conditional Expressions

An `if`/`else` that only picks between two values can be written as a single expression:

```python
age: int = 20
status: str = "adult" if age >= 18 else "minor"
print(status)
```

Output:

```
adult
```

The conditional expression reads as "this value if the condition holds, otherwise that value".
The longer `if`/`else` statement remains the better choice whenever each branch does more than pick a value.
