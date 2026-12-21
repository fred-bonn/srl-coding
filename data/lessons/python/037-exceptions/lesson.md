# Exceptions

In the last lesson we read a constant from inside a function.
In lesson 010, dividing a number by a string caused an error, and we put errors off until later.
Later is now: an error that stops a program is called an *exception*, and a program can catch one.

## Example

The `int` function from lesson 010 turns a string into an integer, but it fails when the string is not a number.
Left alone, the error stops the program with a message such as:

```
ValueError: invalid literal for int() with base 10: 'twelve'
```

A `try` statement handles the error instead:

```python
try:
    age: int = int("twelve")
    print(age)
except ValueError:
    print("That is not a number")
```

Output:

```
That is not a number
```

The `try` block holds the code that might fail.
When an exception occurs in it, Python jumps to the `except` block and runs that instead.
When nothing goes wrong, the `except` block is skipped and the program simply continues after it.

## Exception Types

Every exception has a type, named after the `except` keyword, and the type tells us what went wrong:

- `ValueError`: the type is right but the value is not, as with `int("twelve")`.
- `ZeroDivisionError`: a number was divided by zero.
- `TypeError`: values of the wrong types were combined, as with `"age: " + 42` from lesson 014.

An `except` block catches only the type named after it.
Any other exception still stops the program, which is what we want: an unexpected error should not pass unnoticed.

`int` ignores whitespace around the number, so `int(" 9 ")` evaluates to 9 and needs no `try` at all.

## Raising

A function can also report an error of its own with the `raise` statement:

```python
def withdraw(amount: float) -> float:
    if amount < 0:
        raise ValueError("the amount must not be negative")
    return amount


print(withdraw(10.0))
```

Output:

```
10.0
```

`raise ValueError(...)` creates an exception with our message and ends the function.
Calling `withdraw(-1.0)` would therefore raise a `ValueError` instead of returning a value.
