import ast
import math

import pytest

from main import circle_area


test_cases = [
    (1.0, math.pi),
    (2.0, 4 * math.pi),
]

validation_cases = [
    pytest.param(0.0, 0.0, marks=pytest.mark.validate),
    pytest.param(3.5, 12.25 * math.pi, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("radius", "expected"), test_cases + validation_cases)
def test_circle_area(radius, expected):
    result = circle_area(radius)
    print("\n---------------------------------")
    print(f"Inputs: {radius}")
    print(f"Expected: {expected}")
    print(f"Actual:   {result}")
    assert result == pytest.approx(expected), "your function must compute the area with the exact value of pi"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    imported = any(
        isinstance(node, ast.Import) and any(alias.name == "math" for alias in node.names)
        for node in ast.walk(tree)
    )
    used = any(
        isinstance(node, ast.Attribute) and node.attr == "pi"
        and isinstance(node.value, ast.Name) and node.value.id == "math"
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: the math module imported and math.pi used")
    print(f"Actual:   import: {'used' if imported else 'missing'}, math.pi: {'used' if used else 'missing'}")
    assert imported, "you must import the math module"
    assert used, "you must use math.pi for the value of pi"
