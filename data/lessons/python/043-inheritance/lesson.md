# Inheritance

In the last lesson we defined a class with attributes and methods.
A new class can build on an existing one instead of starting from scratch, which is called *inheritance*.

## Example

```python
class Wallet:
    def __init__(self, balance: float) -> None:
        self.balance = balance

    def deposit(self, amount: float) -> None:
        self.balance += amount


class SavingsWallet(Wallet):
    pass


savings: SavingsWallet = SavingsWallet(10.0)
savings.deposit(5.0)
print(savings.balance)
```

Output:

```
15.0
```

The class name in parentheses, `class SavingsWallet(Wallet)`, makes `SavingsWallet` a *subclass* of `Wallet`.
A subclass has everything its *parent class* defines, which is why `SavingsWallet` works although its body is only `pass`.

## Overriding

A subclass can replace a method of its parent by defining a method with the same name, which is called *overriding*:

```python
class Wallet:
    def __init__(self, balance: float) -> None:
        self.balance = balance

    def deposit(self, amount: float) -> None:
        self.balance += amount


class SavingsWallet(Wallet):
    def deposit(self, amount: float) -> None:
        self.balance += amount + 1.0


savings: SavingsWallet = SavingsWallet(10.0)
savings.deposit(10.0)
print(savings.balance)
```

Output:

```
21.0
```

A savings wallet now credits a bonus of 1 with every deposit.
An object of the parent class still uses the original method, because the override belongs to the subclass alone.

## Super

Often the new method should do what the old one did, and more.
`super()` stands for the parent class, so `super().greet(name)` runs the parent's version of a method:

```python
class Greeter:
    def greet(self, name: str) -> str:
        return f"Hello, {name}!"


class FormalGreeter(Greeter):
    def greet(self, name: str) -> str:
        greeting: str = super().greet(name)
        return "Good day. " + greeting


print(FormalGreeter().greet("Ada"))
```

Output:

```
Good day. Hello, Ada!
```

With `super()`, the behavior of the parent is written in one place only.
If `Greeter` changes its greeting one day, `FormalGreeter` changes along with it.

## The Starter Code

The starter code of this lesson provides the `Wallet` class, marked with a `# Provided helper:` comment, a convention from lesson 013.
You only write the `SavingsWallet` class underneath it.
The tests check that the provided class is unchanged.
