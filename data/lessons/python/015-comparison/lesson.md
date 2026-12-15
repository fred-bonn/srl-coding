# Comparison

In the last lesson, `+` and `*` built new strings.
Expressions can also *compare* values, and a comparison evaluates to a boolean, the type we met in lesson 006.

## Example

The `<` operator evaluates to `True` when the left value is smaller than the right one:

```python
a: int = 2
b: int = 3
print(a < b)
print(b < a)
```

Output:

```
True
False
```

Python has six comparison operators:

- `==`: Evaluates to `True` when both values are equal.
- `!=`: Evaluates to `True` when the values differ.
- `<`: Evaluates to `True` when the left value is smaller.
- `<=`: Evaluates to `True` when the left value is smaller or equal.
- `>`: Evaluates to `True` when the left value is bigger.
- `>=`: Evaluates to `True` when the left value is bigger or equal.

Careful: a single `=` assigns a value to a variable, as we saw in lesson 002, while a double `==` compares two values.
Here are a few more comparisons in action:

```python
age: int = 12
print(age == 12)
print(age != 21)
print(age >= 12)
```

Output:

```
True
True
True
```

Comparisons work on floats the same way: `1.5 < 2` is `True`.

## Comparing Strings

Strings compare in dictionary order, one character at a time:

```python
print("apple" < "banana")
print("pear" > "apple")
```

Output:

```
True
True
```

The expression `"apple" < "banana"` evaluates to `True` because `"apple"` would come first in a dictionary.
One detail worth knowing: every uppercase letter compares as smaller than every lowercase letter, so `"Zebra" < "apple"` is `True`.

Comparing a number to a string, as in `1 < "a"`, is an error.

## Chaining

Comparisons can be chained, the way we write them in math:

```python
age: int = 35
print(18 <= age <= 65)
```

Output:

```
True
```

The chain `18 <= age <= 65` asks whether `age` is at least 18 and at most 65, and evaluates to a single boolean.
