import ast

import pytest

from main import price_of


test_cases = [
    ({"apple": 1.5, "banana": 0.75}, "apple", 1.5),
    ({"apple": 1.5, "banana": 0.75}, "banana", 0.75),
]

validation_cases = [
    pytest.param({"kiwi": 2.25}, "kiwi", 2.25, marks=pytest.mark.validate),
    pytest.param({"a": 0.5, "b": 1.0, "c": 1.5}, "c", 1.5, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("prices", "item", "expected"), test_cases + validation_cases)
def test_price_of(prices, item, expected):
    result = price_of(prices, item)
    print("\n---------------------------------")
    print(f"Inputs: {prices}, {item}")
    print(f"Expected: {expected}")
    print(f"Actual:   {result}")
    assert result == expected, "your function must return the price stored for the item"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    for node in ast.walk(tree):
        if isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute) and node.func.attr == "get":
            print("\n---------------------------------")
            print("Expected: no call to the get method")
            print(f"Actual:   a call to get on line {node.lineno}")
            assert False, f"you may not use the get method (line {node.lineno})"
    found = any(isinstance(node, ast.Subscript) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: the price looked up with [] access")
    print(f"Actual:   {'[] access was used' if found else 'no [] access found'}")
    assert found, "you must look up the price with [] access"
