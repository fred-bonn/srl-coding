import ast

import pytest

from main import letter_grade


test_cases = [
    (95, "A"),
    (85, "B"),
]

validation_cases = [
    pytest.param(90, "A", marks=pytest.mark.validate),
    pytest.param(80, "B", marks=pytest.mark.validate),
    pytest.param(75, "C", marks=pytest.mark.validate),
    pytest.param(70, "C", marks=pytest.mark.validate),
    pytest.param(65, "F", marks=pytest.mark.validate),
    pytest.param(0, "F", marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("score", "expected"), test_cases + validation_cases)
def test_letter_grade(score, expected):
    result = letter_grade(score)
    print("\n---------------------------------")
    print(f"Inputs: {score}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must assign the correct letter for the score"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(
        isinstance(node, ast.If) and any(isinstance(child, ast.If) for child in node.orelse)
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: an if with an elif in your code")
    print(f"Actual:   {'an if/elif chain was used' if found else 'no if/elif chain found'}")
    assert found, "you must decide the grade with if and elif"
