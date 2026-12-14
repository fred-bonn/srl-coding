import ast

import pytest

from main import SavingsWallet, Wallet

# The exact provided Wallet class at the top of the starter, which the user must leave untouched.
FIXED_CODE = (
    "# Provided helper:\n"
    "class Wallet:\n"
    "    def __init__(self, balance: float) -> None:\n"
    "        self.balance = balance\n"
    "\n"
    "    def deposit(self, amount: float) -> None:\n"
    "        self.balance += amount\n"
    "\n"
    "\n"
)


def test_savings_wallet_earns_interest():
    savings = SavingsWallet(10.0)
    savings.deposit(10.0)
    print("\n---------------------------------")
    print("Inputs: savings holding 10.0, a deposit of 10.0")
    print("Expected: a balance of 21.0, the deposit plus 10 percent interest")
    print(f"Actual:   balance: {savings.balance!r}")
    assert savings.balance == pytest.approx(21.0), "a deposit must be credited in full and then earn 10 percent interest"


@pytest.mark.validate
def test_savings_wallet_earns_interest_twice():
    savings = SavingsWallet(0.0)
    savings.deposit(20.0)
    savings.deposit(10.0)
    print("\n---------------------------------")
    print("Inputs: empty savings, deposits of 20.0 and 10.0")
    print("Expected: a balance of 33.0, both deposits plus their interest")
    print(f"Actual:   balance: {savings.balance!r}")
    assert savings.balance == pytest.approx(33.0), "every deposit must earn its 10 percent interest"


@pytest.mark.validate
def test_parent_wallet_unchanged():
    wallet = Wallet(10.0)
    wallet.deposit(5.0)
    print("\n---------------------------------")
    print("Inputs: a plain wallet holding 10.0, a deposit of 5.0")
    print("Expected: a balance of 15.0, with no interest")
    print(f"Actual:   balance: {wallet.balance!r}")
    assert wallet.balance == 15.0, "you may not change the provided Wallet class"


@pytest.mark.validate
def test_restrictions():
    with open("main.py") as f:
        source = f.read()
    provided, _, own = source.partition("class SavingsWallet")
    print("\n---------------------------------")
    print(f"Expected: the provided Wallet class unchanged: {FIXED_CODE!r}")
    print(f"Actual:   code above your class: {provided!r}")
    assert provided == FIXED_CODE, "you may not change the provided Wallet class"
    try:
        tree = ast.parse(source)
    except SyntaxError as e:
        assert False, f"your code has a syntax error: {e}"
    found = any(
        isinstance(node, ast.Call) and isinstance(node.func, ast.Name) and node.func.id == "super"
        for node in ast.walk(tree)
    )
    print("\n---------------------------------")
    print("Expected: a super() call in your deposit method")
    print(f"Actual:   {'super() was called' if found else 'no super() call found'}")
    assert found, "your deposit method must call super().deposit to credit the amount"
