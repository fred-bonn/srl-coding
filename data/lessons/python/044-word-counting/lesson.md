# Word Counting

In the last lesson a subclass extended its parent with `super()`.
This lesson combines much of what we have learned in one small program: it counts how often each word appears in a text.

## Splitting into Words

The string methods from lesson 025 prepare the text.
Lowercasing makes words equal regardless of their case, and `split` cuts the text into words:

```python
text: str = "The cat and the dog"
words: list[str] = text.lower().split()
print(words)
```

Output:

```
['the', 'cat', 'and', 'the', 'dog']
```

Called without arguments, `split` also collapses runs of whitespace:

```python
print("a  b".split())
```

Output:

```
['a', 'b']
```

## Counting

A dictionary from lesson 030 holds the count for each word.
The counting pattern from lesson 031 fills it while a `for` loop from lesson 020 walks over the words:

```python
words: list[str] = ["the", "cat", "and", "the", "dog"]
counts: dict[str, int] = {}
for word in words:
    counts[word] = counts.get(word, 0) + 1
print(counts)
```

Output:

```
{'the': 2, 'cat': 1, 'and': 1, 'dog': 1}
```

A word seen for the first time starts at the default of 0, and every further occurrence adds 1.

## Putting It Together

Your task is to combine these two steps in one function.
The function receives a text, splits it into lowercase words, counts them in a dictionary, and returns the dictionary.

Neither step is new; the exercise lies in connecting them.
With that, the fundamentals of Python are complete, and the rest is practice in combining them.
