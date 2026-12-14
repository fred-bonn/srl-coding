import ast

import pytest

from main import unique


test_cases = [
    (["a", "b", "a"], {"a", "b"}),
    (["x"], {"x"}),
]

validation_cases = [
    pytest.param([], set(), marks=pytest.mark.validate),
    pytest.param(["a", "a", "a"], {"a"}, marks=pytest.mark.validate),
    pytest.param(["b", "c", "b", "d"], {"b", "c", "d"}, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("words", "expected"), test_cases + validation_cases)
def test_unique(words, expected):
    result = unique(words)
    print("\n---------------------------------")
    print(f"Inputs: {words}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must return the distinct words"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(
        (isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and node.func.id == "set")
        or isinstance(node, ast.Set)
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: a set used in your code")
    print(f"Actual:   {'a set was used' if found else 'no set found'}")
    assert found, "you must use a set to drop the duplicates"
