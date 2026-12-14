def write_greeting(path: str, name: str) -> None:
    with open(path, "w") as f:
        f.write(f"Hello, {name}!\n")
