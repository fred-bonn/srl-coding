import ast

import pytest

from main import parse_age


test_cases = [
    ("42", 42),
    ("7", 7),
]

validation_cases = [
    pytest.param("twelve", -1, marks=pytest.mark.validate),
    pytest.param("12a", -1, marks=pytest.mark.validate),
    pytest.param("  9  ", 9, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("text", "expected"), test_cases + validation_cases)
def test_parse_age(text, expected):
    result = parse_age(text)
    print("\n---------------------------------")
    print(f"Inputs: {text}")
    print(f"Expected: {expected}")
    print(f"Actual:   {result}")
    assert result == expected, "your function must parse the age or return -1 when it cannot"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(isinstance(node, ast.Try) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: a try/except in your code")
    print(f"Actual:   {'try/except was used' if found else 'no try/except found'}")
    assert found, "you must use try and except to catch the invalid ages"
