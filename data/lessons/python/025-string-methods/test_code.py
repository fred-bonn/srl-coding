import ast

import pytest

from main import normalize


test_cases = [
    ("  Hello  ", "hello"),
    ("WoRld\n", "world"),
]

validation_cases = [
    pytest.param("\tSpaced\t", "spaced", marks=pytest.mark.validate),
    pytest.param("  MiXeD  ", "mixed", marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("text", "expected"), test_cases + validation_cases)
def test_normalize(text, expected):
    result = normalize(text)
    print("\n---------------------------------")
    print(f"Inputs: {text!r}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must strip the surrounding whitespace and lowercase the text"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    for node in ast.walk(tree):
        if isinstance(node, (ast.For, ast.While)):
            print("\n---------------------------------")
            print("Expected: no loops in your code")
            print(f"Actual:   a loop on line {node.lineno}")
            assert False, f"you may not use a loop (line {node.lineno})"
    methods = []
    for node in ast.walk(tree):
        if isinstance(node, ast.Call) and isinstance(node.func, ast.Attribute):
            methods.append(node.func.attr)
    print("\n---------------------------------")
    print("Expected: calls to the strip and lower methods")
    print(f"Actual:   method calls: {methods}")
    assert "strip" in methods, "you must use the strip method"
    assert "lower" in methods, "you must use the lower method"
