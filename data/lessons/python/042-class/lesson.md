# Classes

In the last lesson we wrote a greeting to a file.
A function bundles steps together, and a *class* bundles values together with the functions that work on them.
We have been using classes all along: `str`, `int`, and `list` are classes, and their methods belong to them.

## Example

```python
class Counter:
    def __init__(self) -> None:
        self.count = 0

    def tick(self) -> None:
        self.count += 1


counter: Counter = Counter()
counter.tick()
counter.tick()
print(counter.count)
```

Output:

```
2
```

A class is defined with `class`, the way a function is defined with `def`.
Calling the class, `Counter()`, creates a value of that type, which is called an *object* or an *instance*.
The method `__init__` runs when the instance is created and sets up its starting state.

Inside a method, `self` stands for the instance that the method is called on.
`self.count = 0` stores the value 0 on the instance; a value stored on an object is called an *attribute*.
After two calls of `tick`, the attribute `count` of our object is 2.

## Methods

A function defined inside a class is a *method*.
The call `counter.tick()` runs the method with `counter` as its `self`, so it is the count of `counter` that goes up.
This is the dot notation from lesson 025: `word.upper()` likewise calls the method `upper` with `word` as `self`.

## State

Every object has its own attributes:

```python
class Counter:
    def __init__(self) -> None:
        self.count = 0

    def tick(self) -> None:
        self.count += 1


first: Counter = Counter()
second: Counter = Counter()
first.tick()
print(first.count)
print(second.count)
```

Output:

```
1
0
```

This is what sets a class apart from a lone function: an object remembers its state between calls.

## Parameters

`__init__` can take parameters, which are passed when the object is created:

```python
class Stopwatch:
    def __init__(self, minutes: int) -> None:
        self.minutes = minutes


watch: Stopwatch = Stopwatch(25)
print(watch.minutes)
```

Output:

```
25
```

In the assignment, the tests create an object of your class and read its `balance` attribute, so the attribute has to be called exactly that.

## String Representation

The method `__str__` decides what `print` shows for an object:

```python
class Stopwatch:
    def __init__(self, minutes: int) -> None:
        self.minutes = minutes

    def __str__(self) -> str:
        return f"{self.minutes} minutes"


print(Stopwatch(25))
```

Output:

```
25 minutes
```
