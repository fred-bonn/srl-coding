import pytest

from main import swap


test_cases = [
    (1, 2, (2, 1)),
    ("a", "b", ("b", "a")),
]

validation_cases = [
    pytest.param(0, -5, (-5, 0), marks=pytest.mark.validate),
    pytest.param(3.5, 2, (2, 3.5), marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("a", "b", "expected"), test_cases + validation_cases)
def test_swap(a, b, expected):
    result = swap(a, b)
    print("\n---------------------------------")
    print(f"Inputs: {a}, {b}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must return the two arguments in reverse order"
