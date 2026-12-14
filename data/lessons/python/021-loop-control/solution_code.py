def until(text: str, stop: str) -> str:
    result: str = ""
    for letter in text:
        if letter == stop:
            break
        result += letter
    return result
