import inspect

import pytest

from main import merge_counts


test_cases = [
    ({"a": 1}, {"b": 2}, {"a": 1, "b": 2}),
    ({"a": 1}, {"a": 2}, {"a": 3}),
]

validation_cases = [
    pytest.param({"x": 5, "y": 1}, {"y": 2, "z": 3}, {"x": 5, "y": 3, "z": 3}, marks=pytest.mark.validate),
    pytest.param({}, {"k": 1}, {"k": 1}, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("a", "b", "expected"), test_cases + validation_cases)
def test_merge_counts(a, b, expected):
    result = merge_counts(a, b)
    print("\n---------------------------------")
    print(f"Inputs: {a}, {b}")
    print(f"Expected: {expected!r}")
    print(f"Actual:   {result!r}")
    assert result == expected, "your function must add both counts together per key"


@pytest.mark.validate
def test_annotations():
    signature = inspect.signature(merge_counts)
    print("\n---------------------------------")
    print("Expected: a: dict[str, int], b: dict[str, int], returning dict[str, int]")
    print(f"Actual:   {signature}")
    assert signature.parameters["a"].annotation == dict[str, int], "you must annotate a as dict[str, int]"
    assert signature.parameters["b"].annotation == dict[str, int], "you must annotate b as dict[str, int]"
    assert signature.return_annotation == dict[str, int], "you must annotate the return type as dict[str, int]"
