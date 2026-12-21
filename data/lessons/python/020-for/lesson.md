# For

In the last lesson, `range` described a sequence of integers.
A `for` loop runs its block once for each value in such a sequence.

## Example

```python
for number in range(3):
    print(number)
```

Output:

```
0
1
2
```

The loop variable, here `number`, takes one value of the sequence per iteration.
The range holds three numbers, so the block runs three times, and the loop ends when the numbers run out.
Counting with `range` in a `for` loop replaces the `while` loops we wrote by hand in the last lesson.

## Looping over Strings

A string is a sequence of characters, so a `for` loop can walk through it too:

```python
for letter in "Hi!":
    print(letter)
```

Output:

```
H
i
!
```

## Building a Result

A loop often builds up a result, one piece per iteration.
Here we collect the letter `a` from a word:

```python
word: str = "banana"
result: str = ""
for letter in word:
    if letter == "a":
        result += letter
print(result)
```

Output:

```
aaa
```

The result starts out empty, and every iteration that finds a match adds to it with `+=`, which joins strings just as `+` does.
The same shape counts instead of collecting: a counter starts at 0, and every match adds 1 to it.
