def count_char(text: str, char: str) -> int:
    count: int = 0
    for letter in text:
        if letter == char:
            count += 1
    return count
