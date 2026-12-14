import ast

import pytest

from main import count_char


test_cases = [
    ("hello", "l", 2),
    ("banana", "a", 3),
]

validation_cases = [
    pytest.param("hello", "z", 0, marks=pytest.mark.validate),
    pytest.param("aaa", "a", 3, marks=pytest.mark.validate),
    pytest.param("Mississippi", "s", 4, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("text", "char", "expected"), test_cases + validation_cases)
def test_count_char(text, char, expected):
    result = count_char(text, char)
    print("\n---------------------------------")
    print(f"Inputs: {text}, {char}")
    print(f"Expected: {expected}")
    print(f"Actual:   {result}")
    assert result == expected, "your function must count how often the character appears in the text"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    for node in ast.walk(tree):
        if isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute) and node.func.attr == "count":
            print("\n---------------------------------")
            print("Expected: no call to the count method")
            print(f"Actual:   a call to count on line {node.lineno}")
            assert False, f"you may not use the count method (line {node.lineno})"
    found = any(isinstance(node, ast.For) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: a for loop in your code")
    print(f"Actual:   {'a for loop was used' if found else 'no for loop found'}")
    assert found, "you must use a for loop to walk over the text"
