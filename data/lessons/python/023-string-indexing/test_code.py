import ast

import pytest

from main import initials


test_cases = [
    ("Ada", "Lovelace", "A.L."),
    ("Grace", "Hopper", "G.H."),
]

validation_cases = [
    pytest.param("Edsger", "Dijkstra", "E.D.", marks=pytest.mark.validate),
    pytest.param("Annie", "Easley", "A.E.", marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("first", "last", "expected"), test_cases + validation_cases)
def test_initials(first, last, expected):
    result = initials(first, last)
    print("\n---------------------------------")
    print(f"Inputs: {first}, {last}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must return each initial followed by a period"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    for node in ast.walk(tree):
        if isinstance(node, ast.Slice):
            print("\n---------------------------------")
            print("Expected: no slicing, only indexing")
            print(f"Actual:   a slice on line {node.lineno}")
            assert False, f"you may not use slicing (line {node.lineno})"
    found = any(isinstance(node, ast.Subscript) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: the initials picked out with indexing")
    print(f"Actual:   {'indexing was used' if found else 'no indexing found'}")
    assert found, "you must pick out the initials with indexing"
