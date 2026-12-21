# Dictionaries

In the last lesson a tuple paired two values by position.
A *dictionary* pairs each *key* with a *value*, and looks values up by key rather than by position.

## Example

```python
prices: dict[str, float] = {"apple": 1.5, "banana": 0.75}
print(prices["apple"])
```

Output:

```
1.5
```

A dictionary literal is written with curly braces, and every pair inside is written `key: value`.
Square brackets after the dictionary look up the value for a key, the same syntax as indexing a list.
The type hint names two types, the keys and then the values, so `dict[str, float]` describes a dictionary with string keys and float values.

## Adding and Changing

An assignment with a key on the left adds a pair, or replaces the value of a key that is already there:

```python
prices: dict[str, float] = {"apple": 1.5}
prices["banana"] = 0.75
prices["apple"] = 1.75
print(prices["banana"])
print(prices["apple"])
```

Output:

```
0.75
1.75
```

A key appears only once in a dictionary, which is why the second assignment replaces the old price instead of adding a second apple.

## Missing Keys

Looking up a key that is not in the dictionary is an error.
The next lesson shows a safe way to ask.

## Looping over Keys

A `for` loop over a dictionary visits its keys one by one:

```python
prices: dict[str, float] = {"apple": 1.5, "banana": 0.75}
for name in prices:
    print(name)
```

Output:

```
apple
banana
```

The keys come in the order in which they were added.
