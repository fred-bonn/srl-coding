import ast

import pytest

from main import until


test_cases = [
    ("hello world", " ", "hello"),
    ("abc", "c", "ab"),
]

validation_cases = [
    pytest.param("abc", "z", "abc", marks=pytest.mark.validate),
    pytest.param("xyz", "x", "", marks=pytest.mark.validate),
    pytest.param("a-b-c", "-", "a", marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("text", "stop", "expected"), test_cases + validation_cases)
def test_until(text, stop, expected):
    result = until(text, stop)
    print("\n---------------------------------")
    print(f"Inputs: {text}, {stop}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must return the characters before the first stop character"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    loop_found = any(isinstance(node, (ast.For, ast.While)) for node in ast.walk(tree))
    break_found = any(isinstance(node, ast.Break) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: a loop that stops with break")
    print(f"Actual:   loop: {'used' if loop_found else 'missing'}, break: {'used' if break_found else 'missing'}")
    assert loop_found, "you must use a loop to walk over the text"
    assert break_found, "you must stop the loop with break"
