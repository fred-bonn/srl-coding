import ast

import pytest

from main import total_with_tax


test_cases = [
    (100.0, 119.0),
    (0.0, 0.0),
]

validation_cases = [
    pytest.param(50.0, 59.5, marks=pytest.mark.validate),
    pytest.param(25.25, 30.0475, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("base", "expected"), test_cases + validation_cases)
def test_total_with_tax(base, expected):
    result = total_with_tax(base)
    print("\n---------------------------------")
    print(f"Inputs: {base}")
    print(f"Expected: {expected}")
    print(f"Actual:   {result}")
    assert result == pytest.approx(expected), "your function must add the tax rate to the base amount"


MARKER = "# Don't touch below this line"

# The exact code below the marker in the starter, which the user must leave untouched.
FIXED_CODE = "\nTAX_RATE: float = 0.19\n"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    below = source.partition(MARKER)[2]
    print("\n---------------------------------")
    print(f"Expected: code below the marker unchanged: {FIXED_CODE!r}")
    print(f"Actual:   code below the marker: {below!r}")
    assert below == FIXED_CODE, "do not change the code below the comment"
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    for node in ast.walk(tree):
        if isinstance(node, ast.Global):
            print("\n---------------------------------")
            print("Expected: no global keyword anywhere in your code")
            print(f"Actual:   a global statement on line {node.lineno}")
            assert False, f"you may not use the global keyword (line {node.lineno})"
