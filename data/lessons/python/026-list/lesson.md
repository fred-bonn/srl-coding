# Lists

In the last lesson, `split` handed us several strings at once.
It handed them back as a *list*: an ordered collection of values.

## Example

```python
fruits: list[str] = ["apple", "banana", "cherry"]
print(fruits)
print(len(fruits))
```

Output:

```
['apple', 'banana', 'cherry']
3
```

A list literal is written with square brackets, and the values in it are its *items*.
The type hint `list[str]` describes a list of strings, and `list[int]` a list of integers, like the one `list(range(4))` gave us in lesson 019.

## Indexing

Indexing, slicing, `len`, and negative indices work exactly as they do for strings in lessons 023 and 024:

```python
fruits: list[str] = ["apple", "banana", "cherry"]
print(fruits[0])
print(fruits[-1])
print(fruits[1:3])
```

Output:

```
apple
cherry
['banana', 'cherry']
```

The index is the position of an item, so the first item has the index 0.

## Changing Items

Unlike a string, a list is *mutable*: its items can be replaced:

```python
fruits: list[str] = ["apple", "banana", "cherry"]
fruits[0] = "avocado"
print(fruits)
```

Output:

```
['avocado', 'banana', 'cherry']
```

On the left-hand side of `=`, an index names the item to replace; on the right-hand side, it reads the item.

A list could hold a mix of types, but a list of a single type is easier to think about and to describe with a type hint, so we will always keep them to one type.
