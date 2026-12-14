# Provided helper:
class Wallet:
    def __init__(self, balance: float) -> None:
        self.balance = balance

    def deposit(self, amount: float) -> None:
        self.balance += amount


class SavingsWallet(Wallet):
    def deposit(self, amount: float) -> None:
        super().deposit(amount)
        self.balance += amount * 0.1
