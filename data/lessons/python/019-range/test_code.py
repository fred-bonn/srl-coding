import ast

import pytest

from main import numbers


test_cases = [
    (0, 5, [0, 1, 2, 3, 4]),
    (3, 7, [3, 4, 5, 6]),
]

validation_cases = [
    pytest.param(10, 13, [10, 11, 12], marks=pytest.mark.validate),
    pytest.param(0, 0, [], marks=pytest.mark.validate),
    pytest.param(-3, 2, [-3, -2, -1, 0, 1], marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("start", "stop", "expected"), test_cases + validation_cases)
def test_numbers(start, stop, expected):
    result = numbers(start, stop)
    print("\n---------------------------------")
    print(f"Inputs: {start}, {stop}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must return every integer from start up to but not including stop"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(
        isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and node.func.id == "range"
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: the range function used in your code")
    print(f"Actual:   {'range was used' if found else 'range was not used'}")
    assert found, "you must use the range function to produce the numbers"
