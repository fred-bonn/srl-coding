# List Methods

In the last lesson we replaced a list item through its index.
Lists come with methods of their own, and because lists are mutable, most of these methods change the list itself.

## Append

`append` adds a value at the end of the list:

```python
fruits: list[str] = ["apple", "banana"]
fruits.append("cherry")
print(fruits)
```

Output:

```
['apple', 'banana', 'cherry']
```

`append` changes the list but does not hand back a new one: the call itself evaluates to `None`.

```python
fruits: list[str] = ["apple", "banana"]
result: None = fruits.append("cherry")
print(result)
print(fruits)
```

Output:

```
None
['apple', 'banana', 'cherry']
```

That is why a function that adds an item returns the list itself afterwards, rather than the result of `append`.

## Insert, Remove, and Pop

```python
fruits: list[str] = ["apple", "banana", "cherry", "kiwi"]
fruits.insert(1, "blueberry")
print(fruits)
fruits.remove("banana")
print(fruits)
last: str = fruits.pop()
print(last)
print(fruits)
```

Output:

```
['apple', 'blueberry', 'banana', 'cherry', 'kiwi']
['apple', 'blueberry', 'cherry', 'kiwi']
kiwi
['apple', 'blueberry', 'cherry']
```

`insert` puts a value at a given index, `remove` deletes the first item equal to a value, and `pop` takes the last item off the list and hands it back.

## Sorting

`sort` puts the items of a list in order:

```python
numbers: list[int] = [3, 1, 2]
numbers.sort()
print(numbers)
```

Output:

```
[1, 2, 3]
```

Like `append`, `sort` changes the list in place.
The function `sorted` instead hands back a new sorted list and leaves the original alone:

```python
numbers: list[int] = [3, 1, 2]
print(sorted(numbers))
print(numbers)
```

Output:

```
[1, 2, 3]
[3, 1, 2]
```

Lists have more methods than these; the full list is in [the documentation](https://docs.python.org/3/tutorial/datastructures.html#more-on-lists).
