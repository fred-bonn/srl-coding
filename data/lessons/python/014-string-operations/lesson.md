# String Operations

In the last lesson we rendered values inside f-strings.
We have been working with strings since the very first lesson, but always whole ones, printed or inserted exactly as they are.
Strings can also be built with operators, using `+` and `*`.

## Example

The `+` operator joins two strings into a new string:

```python
a: str = "Hello, "
b: str = "World!"
print(a + b)
```

Output:

```
Hello, World!
```

Joining strings is called *concatenation*: the expression `a + b` evaluates to a new string with the characters of `b` appended to the characters of `a`.
The same symbol can mean different things for different types: `+` sums numbers and joins strings.
Note that we had to write the comma and the space inside `"Hello, "` ourselves, because `+` joins the strings exactly as they are.

Both operands must be strings.
Adding a number to a string, as in `"age: " + 42`, is an error.
More on errors later!

## Repetition

The `*` operator repeats a string:

```python
line: str = "-" * 10
print(line)
```

Output:

```
----------
```

The left operand is the string and the right operand is the count.
The expression evaluates to a new string with the original repeated that many times:

```python
word: str = "ha"
print(word * 3)
```

Output:

```
hahaha
```

Repeating a string zero times evaluates to the empty string `""`.

## F-Strings

Both of these jobs could also be done with an f-string:

```python
a: str = "Hello, "
b: str = "World!"
print(f"{a}{b}")
```

Output:

```
Hello, World!
```

So when do we use which?
An f-string shines when one string is a template with values dropped into fixed spots, like `f"Hello, {name}!"`.
Concatenation reads best when we already have the finished pieces and just want them glued together.
