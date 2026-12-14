import ast

import pytest

from main import squares


test_cases = [
    (3, [0, 1, 4]),
    (5, [0, 1, 4, 9, 16]),
]

validation_cases = [
    pytest.param(0, [], marks=pytest.mark.validate),
    pytest.param(1, [0], marks=pytest.mark.validate),
    pytest.param(7, [0, 1, 4, 9, 16, 25, 36], marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("up_to", "expected"), test_cases + validation_cases)
def test_squares(up_to, expected):
    result = squares(up_to)
    print("\n---------------------------------")
    print(f"Inputs: {up_to}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must return the squares from 0 up to but not including up_to"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(isinstance(node, ast.ListComp) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: a list comprehension in your code")
    print(f"Actual:   {'a comprehension was used' if found else 'no comprehension found'}")
    assert found, "you must build the list with a list comprehension"
