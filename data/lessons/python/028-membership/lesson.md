# Membership

In the last lesson we changed lists with their methods.
A common question about a list is whether it contains a certain value, and the `in` operator answers it.

## Example

```python
fruits: list[str] = ["apple", "banana", "cherry"]
print("banana" in fruits)
print("kiwi" in fruits)
```

Output:

```
True
False
```

`in` evaluates to `True` when the value on its left is one of the items on its right.
`not in` asks the opposite question:

```python
fruits: list[str] = ["apple", "banana", "cherry"]
print("kiwi" not in fruits)
```

Output:

```
True
```

## Strings

For strings, `in` asks whether one string appears inside another:

```python
print("ell" in "Hello")
print("z" in "Hello")
```

Output:

```
True
False
```

## With Conditions

Since `in` evaluates to a boolean, it fits straight into an `if` from lesson 017:

```python
fruits: list[str] = ["apple", "banana", "cherry"]
fruit: str = "kiwi"
if fruit in fruits:
    print("We have it")
else:
    print("We need to buy it")
```

Output:

```
We need to buy it
```

A loop with a counter could answer the same question, but `in` says it in one short expression.
