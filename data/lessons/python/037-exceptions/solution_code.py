def parse_age(text: str) -> int:
    try:
        return int(text)
    except ValueError:
        return -1
