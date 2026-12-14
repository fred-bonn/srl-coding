import ast

import pytest

from main import without_ends


test_cases = [
    ("python", "ytho"),
    ("slicing", "licin"),
]

validation_cases = [
    pytest.param("kayak", "aya", marks=pytest.mark.validate),
    pytest.param("ab", "", marks=pytest.mark.validate),
    pytest.param("a", "", marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("text", "expected"), test_cases + validation_cases)
def test_without_ends(text, expected):
    result = without_ends(text)
    print("\n---------------------------------")
    print(f"Inputs: {text}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must drop the first and last character"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(isinstance(node, ast.Slice) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: a slice in your code")
    print(f"Actual:   {'a slice was used' if found else 'no slice found'}")
    assert found, "you must use slicing to cut off both ends"
