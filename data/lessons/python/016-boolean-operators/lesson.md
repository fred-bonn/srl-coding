# Boolean Operators

In the last lesson, every comparison evaluated to a single boolean.
A question like "old enough *and* holding a ticket" needs us to combine two booleans into one.
Python has three operators for that: `and`, `or`, and `not`.

## Example

The `and` operator evaluates to `True` when both operands are `True`:

```python
age: int = 7
has_ticket: bool = True
print(age >= 6 and has_ticket)
```

Output:

```
True
```

The left operand `age >= 6` evaluates to a boolean, the right operand is the boolean we stored, and `and` combines the two.
Change `age` to 5 and the whole expression evaluates to `False`, because one side is no longer `True`.

## Or

The `or` operator evaluates to `True` when at least one operand is `True`:

```python
is_raining: bool = False
is_snowing: bool = True
print(is_raining or is_snowing)
```

Output:

```
True
```

Only when both operands are `False` does `or` evaluate to `False`.

## Not

The `not` operator flips a boolean:

```python
print(not True)
print(not False)
```

Output:

```
False
True
```

`not` takes a single operand, written before it, and evaluates to the opposite boolean.
For example, `not is_raining` above would evaluate to `True`.

## Truthiness

The operands do not have to be booleans.
Python converts each operand using truthiness, exactly like the `bool` function from lesson 006:

```python
name: str = ""
print(not name)
print(not "Ada")
```

Output:

```
True
False
```

The empty string is falsy, so `not name` evaluates to `True`.
While learning, we keep the operands of `and` and `or` boolean ourselves, so what an expression evaluates to is never a surprise.

## Grouping

When we combine several operators, parentheses make the grouping explicit:

```python
age: int = 4
has_ticket: bool = False
is_vip: bool = True
print((age >= 6 and has_ticket) or is_vip)
```

Output:

```
True
```

The rider is neither old enough nor holding a ticket, so the group on the left evaluates to `False`.
But `is_vip` is `True`, so the `or` still evaluates to `True`.
Without the parentheses Python would evaluate the `and` first anyway, but writing them keeps the grouping readable.
