# Scope

In the last lesson a function returned a tuple of two values.
Every variable we have declared so far lived in one of two places: inside a function or outside every function.
Where a variable is declared decides where it can be used, which is called its *scope*.

## Local Variables

```python
def double(price: float) -> float:
    result: float = price * 2
    return result


print(double(4.0))
```

Output:

```
8.0
```

The variable `result` is *local* to `double`: it is created on every call and gone once the function returns.
Printing `result` outside the function is an error, because no such variable exists there.
For the same reason, two functions can each use a variable named `result` without interfering with each other.

## Constants

A variable declared outside every function can be read from anywhere in the file:

```python
EXCHANGE_RATE: float = 1.25


def to_euros(dollars: float) -> float:
    return dollars * EXCHANGE_RATE


print(to_euros(10.0))
```

Output:

```
12.5
```

Such a variable is *module-level*.
A module-level variable that no function changes is a *constant*, and by convention its name is written in capital letters.
A constant gives a value a name and a single place to change it.

## Shadowing

A parameter or local variable may share its name with a module-level variable:

```python
name: str = "Ada"


def greet(name: str) -> str:
    return f"Hello, {name}!"


print(greet("Bob"))
print(name)
```

Output:

```
Hello, Bob!
Ada
```

Inside the function, the parameter `name` is used; it *shadows* the module-level variable.
The module-level `name` is not changed by the call.

A function can change a module-level variable with the `global` keyword, but that makes a program hard to follow, and we never do it in this course.
Functions read constants and return their results instead.

## The Starter Code

The starter code of this lesson declares the constant `TAX_RATE` below a `# Don't touch below this line` comment, a convention we met in lesson 002.
Your function goes above that comment and reads the constant.
The tests check that the code below the comment is unchanged, so that every solution computes with the same tax rate.
