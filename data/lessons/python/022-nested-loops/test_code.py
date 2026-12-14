import ast

import pytest

from main import multiplication_table


test_cases = [
    (2, '   1   2\n   2   4\n'),
    (3, '   1   2   3\n   2   4   6\n   3   6   9\n'),
]

validation_cases = [
    pytest.param(4, '   1   2   3   4\n   2   4   6   8\n   3   6   9  12\n   4   8  12  16\n', marks=pytest.mark.validate),
    pytest.param(5, '   1   2   3   4   5\n   2   4   6   8  10\n   3   6   9  12  15\n   4   8  12  16  20\n   5  10  15  20  25\n', marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("n", "expected"), test_cases + validation_cases)
def test_multiplication_table(n, expected):
    result = multiplication_table(n)
    print("\n---------------------------------")
    print(f"Inputs: {n}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your table must show every product, right-aligned to a width of 4, one row per line"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(
        isinstance(node, ast.For) and any(isinstance(child, ast.For) for child in node.body)
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: a for loop inside a for loop")
    print(f"Actual:   {'nested loops were used' if found else 'no nested loops found'}")
    assert found, "you must use nested for loops to build the table"
