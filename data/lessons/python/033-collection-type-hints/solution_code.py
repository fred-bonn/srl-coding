def merge_counts(a: dict[str, int], b: dict[str, int]) -> dict[str, int]:
    merged: dict[str, int] = {}
    for key, count in a.items():
        merged[key] = count
    for key, count in b.items():
        merged[key] = merged.get(key, 0) + count
    return merged
