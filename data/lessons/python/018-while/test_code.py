import ast

import pytest

from main import sum_to


test_cases = [
    (1, 1),
    (5, 15),
]

validation_cases = [
    pytest.param(0, 0, marks=pytest.mark.validate),
    pytest.param(37, 703, marks=pytest.mark.validate),
    pytest.param(100, 5050, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("n", "expected"), test_cases + validation_cases)
def test_sum_to(n, expected):
    result = sum_to(n)
    print("\n---------------------------------")
    print(f"Inputs: {n}")
    print(f"Expected: {expected}")
    print(f"Actual:   {result}")
    assert result == expected, "your function must add up every integer from 1 to n"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(isinstance(node, ast.While) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: a while loop in your code")
    print(f"Actual:   {'a while loop was used' if found else 'no while loop found'}")
    assert found, "you must use a while loop to add up the numbers"
