# Collection Type Hints

In the last lesson we met the last of our collections.
Since lesson 012 our code has carried type hints, and along the way we have used hints such as `list[str]` and `dict[str, int]`.
This lesson gathers them in one place.

## Example

The hint for a collection is the name of the collection followed by the types it holds, in square brackets:

- `list[str]`: a list of strings.
- `tuple[int, int]`: a pair of integers, with one type per position.
- `dict[str, float]`: a dictionary with string keys and float values.
- `set[int]`: a set of integers.

A hint matters most where an empty collection is created, because an empty list by itself does not show what it will hold.

## Why Hints Help

The hints of a function tell us what it needs and what it gives back, without reading its body:

```python
def basket_total(prices: dict[str, float]) -> float:
    amount: float = 0.0
    for price in prices.values():
        amount += price
    return amount


print(basket_total({"apple": 1.5, "banana": 0.75}))
```

Output:

```
2.25
```

The hints say that `basket_total` takes a dictionary that maps strings to floats, and returns a float.
Any value of that type can be passed in, so the function works for every price list of this shape.

## Nested Hints

A hint can contain other hints:

```python
teams: dict[str, list[str]] = {"red": ["Ada", "Bob"]}
print(teams["red"][1])
```

Output:

```
Bob
```

`dict[str, list[str]]` describes a dictionary whose values are lists of strings.

The starter code of this lesson already carries hints of this kind, and the tests check that they are still there, so keep them as they are.
