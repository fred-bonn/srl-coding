import pytest

from main import min_max


test_cases = [
    ([1.5, -2.0, 3.25], (-2.0, 3.25)),
    ([5.0, 5.0], (5.0, 5.0)),
]

validation_cases = [
    pytest.param([7.75], (7.75, 7.75), marks=pytest.mark.validate),
    pytest.param([0.0, -1.5, 2.5, 0.25], (-1.5, 2.5), marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("numbers", "expected"), test_cases + validation_cases)
def test_min_max(numbers, expected):
    result = min_max(numbers)
    print("\n---------------------------------")
    print(f"Inputs: {numbers}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must return the smallest and largest value, smallest first"
