import ast

import pytest

from main import can_ride


test_cases = [
    (6, True, True),
    (5, True, False),
]

validation_cases = [
    pytest.param(6, False, False, marks=pytest.mark.validate),
    pytest.param(7, True, True, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("age", "has_ticket", "expected"), test_cases + validation_cases)
def test_can_ride(age, has_ticket, expected):
    result = can_ride(age, has_ticket)
    print("\n---------------------------------")
    print(f"Inputs: {age}, {has_ticket}")
    print(f"Expected: {expected}")
    print(f"Actual:   {result}")
    assert result == expected, "a rider may ride when they are at least 6 years old and hold a ticket"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(
        isinstance(node, ast.BoolOp) and isinstance(node.op, ast.And)
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: the two conditions combined with 'and'")
    actual = "the 'and' operator was used" if found else "no 'and' operator found"
    print(f"Actual:   {actual}")
    assert found, "you must combine the two conditions with 'and'"
