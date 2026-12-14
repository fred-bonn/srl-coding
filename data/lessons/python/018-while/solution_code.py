def sum_to(n: int) -> int:
    total: int = 0
    i: int = 1
    while i <= n:
        total += i
        i += 1
    return total
