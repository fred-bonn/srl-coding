# Sets

In the last lesson we counted things in a dictionary.
A *set* is a collection of values, like a list, with two differences: it holds each value at most once, and its values have no order.

## Example

```python
fruits: set[str] = {"apple", "banana", "apple"}
print(len(fruits))
print("apple" in fruits)
```

Output:

```
2
True
```

A set literal is written with curly braces, like a dictionary, but with values only.
The duplicate `apple` is stored only once, so the set holds two values.
The `in` operator from lesson 028 works on sets as well.

We print the length instead of the set itself, because a set has no order in which to print its values.

## From a List

`set` builds a set from any collection, which is the shortest way to drop duplicates:

```python
words: list[str] = ["a", "b", "a", "c", "b"]
unique: set[str] = set(words)
print(len(unique))
print("b" in unique)
```

Output:

```
3
True
```

## Adding and Removing

```python
unique: set[str] = {"a", "b"}
unique.add("c")
unique.discard("a")
print(len(unique))
print("a" in unique)
```

Output:

```
2
False
```

`add` puts a value into the set, and `discard` takes it out.
Discarding a value that is not in the set does nothing.

## Empty Sets

Empty curly braces, `{}`, make an empty dictionary, so an empty set is written with the `set` function on its own: `set()`.
