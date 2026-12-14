import ast

import pytest

from main import word_counts


test_cases = [
    ("the cat the", {"the": 2, "cat": 1}),
    ("one two two", {"one": 1, "two": 2}),
]

validation_cases = [
    pytest.param("Hello hello HELLO", {"hello": 3}, marks=pytest.mark.validate),
    pytest.param("  spaced   out  ", {"spaced": 1, "out": 1}, marks=pytest.mark.validate),
    pytest.param("a", {"a": 1}, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("text", "expected"), test_cases + validation_cases)
def test_word_counts(text, expected):
    result = word_counts(text)
    print("\n---------------------------------")
    print(f"Inputs: {text}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must count each word case-insensitively, ignoring extra whitespace"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(isinstance(node, ast.For) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: a for loop in your code")
    print(f"Actual:   {'a for loop was used' if found else 'no for loop found'}")
    assert found, "you must use a for loop to count the words"
