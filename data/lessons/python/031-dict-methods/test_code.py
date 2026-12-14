import ast

import pytest

from main import stock_label


test_cases = [
    ({"apple": 3, "banana": 0}, "apple", "apple: 3"),
    ({"apple": 3, "banana": 0}, "banana", "banana: 0"),
]

validation_cases = [
    pytest.param({"cherry": 12}, "cherry", "cherry: 12", marks=pytest.mark.validate),
    pytest.param({"apple": 3}, "kiwi", "kiwi: 0", marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("stock", "item", "expected"), test_cases + validation_cases)
def test_stock_label(stock, item, expected):
    result = stock_label(stock, item)
    print("\n---------------------------------")
    print(f"Inputs: {stock}, {item}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your label must be the item, a colon, and the stored count (0 when unknown)"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(
        isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute) and node.func.attr == "get"
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: the get method used in your code")
    print(f"Actual:   {'get was used' if found else 'get was not used'}")
    assert found, "you must use the get method to read the count"
