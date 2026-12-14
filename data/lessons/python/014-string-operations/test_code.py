import ast

import pytest

from main import repeat


test_cases = [
    ("ab", 3, "ababab"),
    ("x", 5, "xxxxx"),
]

validation_cases = [
    pytest.param("ha", 2, "haha", marks=pytest.mark.validate),
    pytest.param("ab", 0, "", marks=pytest.mark.validate),
    pytest.param("hi", 1, "hi", marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("text", "times", "expected"), test_cases + validation_cases)
def test_repeat(text, times, expected):
    result = repeat(text, times)
    print("\n---------------------------------")
    print(f"Inputs: {text}, {times}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must repeat the text the given number of times"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(
        isinstance(node, ast.BinOp) and isinstance(node.op, ast.Mult)
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: the * operator used somewhere in your code")
    print(f"Actual:   {'the * operator was used' if found else 'no * operator found'}")
    assert found, "you must use the * operator to repeat the text"
