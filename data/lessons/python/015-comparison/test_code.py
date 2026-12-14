import ast

import pytest

from main import is_between


test_cases = [
    (5, 1, 10, True),
    (1, 1, 10, True),
]

validation_cases = [
    pytest.param(10, 1, 10, True, marks=pytest.mark.validate),
    pytest.param(0, 1, 10, False, marks=pytest.mark.validate),
    pytest.param(11, 1, 10, False, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("value", "low", "high", "expected"), test_cases + validation_cases)
def test_is_between(value, low, high, expected):
    result = is_between(value, low, high)
    print("\n---------------------------------")
    print(f"Inputs: {value}, {low}, {high}")
    print(f"Expected: {expected}")
    print(f"Actual:   {result}")
    assert result == expected, "your function must decide whether the value lies between the bounds, bounds included"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    ordering_found = False
    for node in ast.walk(tree):
        if isinstance(node, ast.BoolOp):
            print("\n---------------------------------")
            print(f"Expected: no 'and' or 'or' in your code")
            print(f"Actual:   a boolean operator on line {node.lineno}")
            assert False, f"you may not use 'and' or 'or' (line {node.lineno})"
        if isinstance(node, ast.Compare) and any(isinstance(op, ast.In) for op in node.ops):
            print("\n---------------------------------")
            print("Expected: no 'in' operator in your code")
            print(f"Actual:   an 'in' comparison on line {node.lineno}")
            assert False, f"you may not use 'in' (line {node.lineno})"
        if isinstance(node, ast.Compare) and any(
            isinstance(op, (ast.Lt, ast.LtE, ast.Gt, ast.GtE)) for op in node.ops
        ):
            ordering_found = True
    print("\n---------------------------------")
    print("Expected: a comparison operator like <=, <, >, or >= in your code")
    print(f"Actual:   {'a comparison was used' if ordering_found else 'no comparison found'}")
    assert ordering_found, "you must decide with comparison operators like <= and >="
