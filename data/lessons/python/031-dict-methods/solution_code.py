def stock_label(stock: dict[str, int], item: str) -> str:
    return f"{item}: {stock.get(item, 0)}"
