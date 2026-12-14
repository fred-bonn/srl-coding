import ast

import pytest

from main import greet


def test_greet_with_greeting():
    result = greet("Bob", "Greetings")
    output = str(result).lower()
    print("\n---------------------------------")
    print('Inputs: name "bob", greeting "greetings"')
    print('Expected: "greetings" and "bob" in the returned string, in that order')
    print(f"Actual:   {result!r}")
    assert "greetings" in output, "your function must use the greeting parameter"
    assert "bob" in output, "your function must use the name parameter"
    assert output.index("greetings") < output.index("bob"), "the greeting must come before the name"


@pytest.mark.validate
def test_greet_with_default():
    result = greet("Ada")
    output = str(result).lower()
    print("\n---------------------------------")
    print('Inputs: name "ada" only')
    print('Expected: "hello" and "ada" in the returned string, in that order')
    print(f"Actual:   {result!r}")
    assert "hello" in output, "calling with only a name must use the default greeting 'Hello'"
    assert "ada" in output, "your function must use the name parameter"
    assert output.index("hello") < output.index("ada"), "the greeting must come before the name"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = False
    for node in ast.walk(tree):
        if isinstance(node, ast.FunctionDef) and node.name == "greet":
            defaults = node.args.defaults
            if defaults:
                defaulted = [arg.arg for arg in node.args.args[len(defaults):]]
                found = "greeting" in defaulted
    print("\n---------------------------------")
    print("Expected: a default value on the greeting parameter")
    print(f"Actual:   {'a default was found' if found else 'no default was found'}")
    assert found, "the greeting parameter must have a default value in the signature"
