def multiplication_table(n: int) -> str:
    table: str = ""
    for row in range(1, n + 1):
        for column in range(1, n + 1):
            table += f"{row * column:4}"
        table += "\n"
    return table
