import ast

import pytest

from main import write_greeting


def test_writes_greeting(tmp_path):
    path = tmp_path / "greeting.txt"
    write_greeting(str(path), "Ada")
    print("\n---------------------------------")
    print('Inputs: a path to a new file, name "ada"')
    print('Expected: a file containing "hello" and "ada", in that order')
    print(f"Actual:   file exists: {path.exists()}")
    assert path.exists(), "you must write a file at the given path"
    content = path.read_text().lower()
    print(f"Actual:   file contents: {content!r}")
    assert "hello" in content, "your file must greet the person"
    assert "ada" in content, "you must use the name parameter in the greeting"
    assert content.index("hello") < content.index("ada"), "the greeting must come before the name"


@pytest.mark.validate
def test_uses_name(tmp_path):
    path = tmp_path / "greeting.txt"
    write_greeting(str(path), "Bob")
    print("\n---------------------------------")
    print('Inputs: a path to a new file, name "bob"')
    print('Expected: a file containing "bob"')
    print(f"Actual:   file exists: {path.exists()}")
    assert path.exists(), "you must write a file at the given path"
    content = path.read_text().lower()
    print(f"Actual:   file contents: {content!r}")
    assert "bob" in content, "you must use the name parameter in the greeting"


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
