# Dictionary Methods

In the last lesson we looked values up with `[]`, which fails for a key that is missing.
Dictionaries have methods for the questions that `[]` cannot answer on its own.

## Get

`get` looks up a key without failing:

```python
stock: dict[str, int] = {"apple": 3, "banana": 5}
print(stock.get("apple"))
print(stock.get("kiwi"))
print(stock.get("kiwi", 0))
```

Output:

```
3
None
0
```

`get` takes the key and, optionally, a default for when the key is missing.
Without a default, a missing key gives back `None`, the value we met in lesson 005.

## Keys, Values, and Items

Three methods hand back the keys, the values, or the key-and-value pairs:

```python
stock: dict[str, int] = {"apple": 3, "banana": 5}
for name in stock.keys():
    print(name)
for count in stock.values():
    print(count)
for name, count in stock.items():
    print(name, count)
```

Output:

```
apple
banana
3
5
apple 3
banana 5
```

Looping over a dictionary directly, as in the last lesson, is the same as looping over `keys()`.
`items()` hands out pairs, which we unpack in the loop header exactly like the pairs from `enumerate` in lesson 029.

## Membership

`in` asks whether a key exists:

```python
stock: dict[str, int] = {"apple": 3}
print("apple" in stock)
print("kiwi" in stock)
```

Output:

```
True
False
```

## Counting

`get` with a default of 0 is the usual way to count things:

```python
counts: dict[str, int] = {}
for letter in "aab":
    counts[letter] = counts.get(letter, 0) + 1
print(counts)
```

Output:

```
{'a': 2, 'b': 1}
```

The first `a` finds no count yet and starts at 0; every later occurrence adds 1 to the count that is already there.
