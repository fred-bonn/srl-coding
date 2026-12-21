# Default Arguments

In the last lesson we gathered the type hints for collections.
A parameter can be given a *default value*, which is used whenever a call leaves that argument out.

## Example

```python
def greet(name: str, greeting: str = "Hello") -> str:
    return f"{greeting}, {name}!"


print(greet("Ada"))
print(greet("Bob", "Greetings"))
```

Output:

```
Hello, Ada!
Greetings, Bob!
```

In the parameter list, `greeting: str = "Hello"` gives `greeting` the default value `"Hello"`.
The first call leaves the argument out, so the default is used.
The second call passes an argument, which replaces the default.

A parameter with a default value must come after the parameters without one, so `def greet(greeting: str = "Hello", name: str)` would not be allowed.

## Keyword Arguments

Arguments can also be passed by name:

```python
def introduce(name: str, age: int = 0, city: str = "Berlin") -> str:
    return f"{name}, {age}, from {city}"


print(introduce("Ada", city="London"))
```

Output:

```
Ada, 0, from London
```

`city="London"` is a *keyword argument*.
So far we have passed *positional arguments*, which are matched to parameters by their position.
Keyword arguments pick a parameter by name, which lets us skip the ones in between, as we skipped `age` here.

## The Starter Code

This time the function signature in the starter code is incomplete on purpose: it has no default value yet.
Adding the default value is part of the task.
The tests call your function with and without the second argument, so both calls must work.
