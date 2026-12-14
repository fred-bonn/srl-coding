def total_with_tax(base: float) -> float:
    tax: float = base * TAX_RATE
    return base + tax


# Don't touch below this line
TAX_RATE: float = 0.19
