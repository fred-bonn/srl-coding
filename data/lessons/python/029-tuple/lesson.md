# Tuples

In the last lesson, `in` checked whether a list held a value.
A *tuple* is a lot like a list: an ordered collection of values with an index for each.
The difference is that a tuple, like a string, cannot be changed.

## Example

```python
point: tuple[int, int] = (3, 4)
print(point)
print(point[0])
print(len(point))
```

Output:

```
(3, 4)
3
2
```

A tuple literal is written with parentheses, and indexing works as for lists.
A tuple has a fixed length, so its type hint lists the type of every position: `tuple[int, int]` describes a pair of integers.
Assigning to an item, as in `point[0] = 5`, is an error.

## Packing and Unpacking

Several variables separated by commas on the left of `=` *unpack* the tuple on the right, one value per variable:

```python
x: int = 1
y: int = 2
x, y = y, x
print(x, y)
```

Output:

```
2 1
```

On the right, `y, x` packs the two values into a tuple; on the left, that tuple is unpacked back into the variables.
This is the shortest way to swap two variables.

A tuple of a single value needs a comma to tell it apart from a value in parentheses: `(5,)` is a tuple, while `(5)` is just the number 5.

## Returning Tuples

A function that returns several values really returns one tuple, which the caller can unpack:

```python
def ends(items: list[str]) -> tuple[str, str]:
    return items[0], items[-1]


first: str
last: str
first, last = ends(["Ada", "Bob", "Cyd"])
print(first)
print(last)
```

Output:

```
Ada
Cyd
```

An unpacking assignment has no place for type hints, so the variables are declared on their own lines beforehand.

## Enumerate

When looping over a list, we sometimes need the index along with the item.
`enumerate` hands out pairs of index and item, which unpack right in the loop header:

```python
fruits: list[str] = ["apple", "banana"]
for index, fruit in enumerate(fruits):
    print(index, fruit)
```

Output:

```
0 apple
1 banana
```
