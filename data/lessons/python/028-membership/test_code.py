import ast

import pytest

from main import contains


test_cases = [
    (["apple", "banana"], "apple", True),
    (["apple"], "banana", False),
]

validation_cases = [
    pytest.param([], "apple", False, marks=pytest.mark.validate),
    pytest.param(["x", "y", "z"], "y", True, marks=pytest.mark.validate),
    pytest.param(["cat", "dog"], "bird", False, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("items", "word", "expected"), test_cases + validation_cases)
def test_contains(items, word, expected):
    result = contains(items, word)
    print("\n---------------------------------")
    print(f"Inputs: {items}, {word}")
    print(f"Expected: {expected}")
    print(f"Actual:   {result}")
    assert result == expected, "your function must decide whether the word appears in the items"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(
        isinstance(node, ast.Compare) and any(isinstance(op, ast.In) for op in node.ops)
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: the in operator used in your code")
    print(f"Actual:   {'the in operator was used' if found else 'no in operator found'}")
    assert found, "you must use the in operator to test for membership"
