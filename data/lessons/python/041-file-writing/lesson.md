# Writing Files

In the last lesson we read a file with `open`.
The same function writes files: a second argument, the *mode*, says what to do with the file.

## Example

```python
with open("greeting.txt", "w") as f:
    f.write("Hello, World!\n")
```

The mode `"w"` stands for *write*.
Python creates the file if it does not exist yet, and empties it if it does.
The method `write` adds the string to the file exactly as it is, without a newline, so we write `\n` ourselves, as in lesson 013.

Reading the file back shows what was written:

```python
with open("greeting.txt") as f:
    print(f.readlines())
```

Output:

```
['Hello, World!\n']
```

Without a mode, `open` uses `"r"` for *read*, the mode we relied on in the last lesson.

## Append

The mode `"w"` throws away everything the file held before.
The mode `"a"`, short for *append*, adds to the end of the file instead:

```python
with open("greeting.txt", "a") as f:
    f.write("Goodbye, World!\n")

with open("greeting.txt") as f:
    print(f.readlines())
```

Output:

```
['Hello, World!\n', 'Goodbye, World!\n']
```

Both lines are in the file now.

The function in this lesson takes the path of the file to write.
The tests pass it a path in a temporary folder and read the file back afterwards.
