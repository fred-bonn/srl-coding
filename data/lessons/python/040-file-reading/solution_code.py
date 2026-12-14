def count_lines(path: str) -> int:
    with open(path) as f:
        return len(f.readlines())
