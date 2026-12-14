import ast

import pytest

from main import register


test_cases = [
    (["ada"], "bob", ["ada", "bob"]),
    ([], "carol", ["carol"]),
]

validation_cases = [
    pytest.param(["ada", "bob"], "dave", ["ada", "bob", "dave"], marks=pytest.mark.validate),
    pytest.param(["x"], "y", ["x", "y"], marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("guests", "name", "expected"), test_cases + validation_cases)
def test_register(guests, name, expected):
    result = register(guests, name)
    print("\n---------------------------------")
    print(f"Inputs: {guests}, {name}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must return the guests with the name added at the end"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(
        isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute) and node.func.attr == "append"
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: the append method used in your code")
    print(f"Actual:   {'append was used' if found else 'append was not used'}")
    assert found, "you must use the append method to add the name"
