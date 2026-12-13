# Provided helper:
class Wallet:
    def __init__(self, balance: float) -> None:
        self.balance = balance

    def deposit(self, amount: float) -> None:
        self.balance += amount


class SavingsWallet(Wallet):
    def deposit(self, amount: float) -> None:
        pass
