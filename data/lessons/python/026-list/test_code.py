import ast

import pytest

from main import first_and_last


test_cases = [
    (["apple", "banana", "cherry"],),
    (["red", "green", "blue", "yellow"],),
]

validation_cases = [
    pytest.param(["solo"], marks=pytest.mark.validate),
    pytest.param(["x", "y"], marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("items",), test_cases + validation_cases)
def test_first_and_last(items):
    result = first_and_last(items)
    output = str(result).lower()
    first = items[0].lower()
    last = items[-1].lower()
    print("\n---------------------------------")
    print(f"Inputs: {items}")
    print(f"Expected: a sentence naming {first!r} first and {last!r} last")
    print(f"Actual:   {result!r}")
    assert first in output, "your sentence must name the first item"
    assert last in output, "your sentence must name the last item"
    assert output.index(first) <= output.index(last), "the first item must be named before the last"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(isinstance(node, ast.Subscript) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: the items picked out with indexing")
    print(f"Actual:   {'indexing was used' if found else 'no indexing found'}")
    assert found, "you must pick out the first and last items with indexing"
