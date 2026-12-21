# Imports

In the last lesson we caught exceptions.
Python ships with a large *standard library* of ready-made code, organized in *modules*.
For example, the `math` module holds mathematical constants and functions.

## Example

```python
import math


print(math.pi)
print(math.sqrt(16))
```

Output:

```
3.141592653589793
4.0
```

`import math` makes the module available, and `math.pi` is the constant `pi` inside it.
A module's contents are reached with a dot, like the methods from lesson 025.
We could write 3.14159 by hand, but the module's value is exact to its last digit, and its name says what it means.

The `math` module has many more functions; they are listed in [the documentation](https://docs.python.org/3/library/math.html).

## From Import

A single name can be imported from a module, and is then used on its own:

```python
from math import pi

print(pi)
```

Output:

```
3.141592653589793
```

Both forms give us the same value.
The first form shows where a name comes from, which helps in longer programs, so we prefer it.

## The Standard Library

The `math` module is one of many.
The `random` module provides random numbers: `random.randint(1, 6)` evaluates to a random integer from 1 to 6, so a program that prints it shows something different on every run.

Importing a module only makes its names available.
We import what a program uses, and nothing more.
