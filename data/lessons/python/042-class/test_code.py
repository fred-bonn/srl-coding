import ast

import pytest

from main import Wallet


def test_wallet_stores_balance():
    wallet = Wallet(10.0)
    print("\n---------------------------------")
    print("Inputs: a new wallet with a starting balance of 10.0")
    print("Expected: the wallet remembers 10.0")
    print(f"Actual:   has a balance attribute: {hasattr(wallet, 'balance')}")
    assert hasattr(wallet, "balance"), "your wallet must store its balance on self"
    print(f"Actual:   balance: {wallet.balance!r}")
    assert wallet.balance == 10.0, "your wallet must start with the given balance"


def test_wallet_deposit_adds():
    wallet = Wallet(10.0)
    wallet.deposit(5.0)
    print("\n---------------------------------")
    print("Inputs: a wallet holding 10.0, a deposit of 5.0")
    print("Expected: a balance of 15.0")
    print(f"Actual:   balance: {wallet.balance!r}")
    assert wallet.balance == 15.0, "your deposit must add the amount to the stored balance"


@pytest.mark.validate
def test_wallet_keeps_counting():
    wallet = Wallet(0.0)
    wallet.deposit(2.5)
    wallet.deposit(0.5)
    print("\n---------------------------------")
    print("Inputs: an empty wallet, deposits of 2.5 and 0.5")
    print("Expected: a balance of 3.0")
    print(f"Actual:   balance: {wallet.balance!r}")
    assert wallet.balance == 3.0, "your wallet must keep track across several deposits"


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
        if isinstance(node, (ast.Assign, ast.AnnAssign)):
            target = node.targets[0] if isinstance(node, ast.Assign) else node.target
            if isinstance(target, ast.Attribute) and target.attr == "balance":
                found = True
    print("\n---------------------------------")
    print("Expected: the starting balance stored on self in __init__")
    print(f"Actual:   {'a balance stored on self' if found else 'no balance stored on self'}")
    assert found, "your __init__ must store the starting balance on self"
