# Reading Files

In the last lesson a comprehension built a list in one line.
Programs often need data that lives outside the program, in a file.
Python's `open` function opens a file so that we can read it.

## Example

Suppose a file named `notes.txt` sits next to our program and contains three lines:

```
First line
Second line
Third line
```

This program reads the whole file:

```python
with open("notes.txt") as f:
    content: str = f.read()
print(content)
```

Output:

```
First line
Second line
Third line

```

`open` takes the path of a file and gives back a *file object*.
The method `read` hands back the whole file as one string.
The output ends with an empty line, because the last line of the file ends with a newline and `print` adds another one.

The file object is created by a `with` statement, which makes sure that the file is closed again after the block, even when an error interrupts it.
Always open files with `with`.

## Lines

`readlines` hands back a list with one string per line:

```python
with open("notes.txt") as f:
    lines: list[str] = f.readlines()
print(lines)
```

Output:

```
['First line\n', 'Second line\n', 'Third line\n']
```

Each line keeps its newline character, which the list shows as `\n`.

A file object can also be looped over, which gives one line at a time:

```python
with open("notes.txt") as f:
    for line in f:
        print(line.rstrip())
```

Output:

```
First line
Second line
Third line
```

`rstrip` from lesson 025 removes each line's newline, so that `print` does not add a second one.

## Paths

`"notes.txt"` is a *relative path*: Python looks for the file in the folder that the program runs from.
An *absolute path*, such as `/home/ada/notes.txt`, names the file no matter where the program runs.

The function in this lesson takes a path as its parameter.
The tests pass it the path of a file that they create themselves, so your function must work for any file it is given.
