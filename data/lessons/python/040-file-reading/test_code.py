import ast

import pytest

from main import count_lines


test_cases = [
    ("one\n", 1),
    ("one\ntwo\nthree\n", 3),
]

validation_cases = [
    pytest.param("a\nb\nc\nd\n", 4, marks=pytest.mark.validate),
    pytest.param("", 0, marks=pytest.mark.validate),
    pytest.param("no trailing newline", 1, marks=pytest.mark.validate),
]


@pytest.mark.parametrize(("content", "expected"), test_cases + validation_cases)
def test_count_lines(tmp_path, content, expected):
    path = tmp_path / "lines.txt"
    path.write_text(content)
    result = count_lines(str(path))
    print("\n---------------------------------")
    print(f"Inputs: a file containing {content!r}")
    print(f"Expected: {expected}")
    print(f"Actual:   {result}")
    assert result == expected, "your function must count the lines in the file"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(isinstance(node, ast.With) for node in ast.walk(tree))
    print("\n---------------------------------")
    print("Expected: the file opened with a with statement")
    print(f"Actual:   {'a with statement was used' if found else 'no with statement found'}")
    assert found, "you must open the file with a with statement"
