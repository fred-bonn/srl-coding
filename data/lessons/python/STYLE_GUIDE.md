# Lesson Style Guide

How to author and maintain the lessons in this directory.
Everything here is generalized from the implemented lessons; when adding a lesson, make it match.

## Lesson structure

Every lesson is a directory with exactly six files:

| File               | Purpose                                              |
|--------------------|------------------------------------------------------|
| `lesson.md`        | The lesson text: explanation and examples.            |
| `assignment.md`    | The task the learner must solve, plus restrictions.   |
| `metadata.json`    | Lesson metadata (difficulty, topic).                  |
| `starter_code.py`  | Starting point copied into the learner's `main.py`. For unit lessons, a stub with the signature and `pass` bodies. May provide helper functions, marked with a `# Provided helper:` comment. |
| `solution_code.py` | A reference solution that passes every test.          |
| `test_code.py`     | The tests the solution is checked against.            |

Directory names are `NNN-topic-name`: zero-padded number, lowercase, hyphenated.
Numbers define the order lessons are taken in. When inserting a lesson, renumber the later ones with `git mv`.

## lesson.md

- Title is the bare topic, capitalized: `# Booleans`, `# Format Specifiers`. No "in Python" suffix.
- One concept per lesson. A lesson introduces exactly one type or idea, and builds on the previous ones.
- Voice: personal ("we"), addressing the learner as "you" when explaining assignment mechanics.
- Spelling: American.
- Paragraphs are written one sentence per line.
- Every snippet is runnable. Snippets that print something are followed by an `Output:` block showing their exact output; run every snippet and verify its block before submitting.
- The first section is usually `## Example`; naming it after the concept it shows (`## Parameters`) is equally fine.
- Extra sections (`## Truthiness`, `## Assignments`, `## Helper Functions`, ...) are allowed when the concept needs them, in the same style.
- Inline code comments use two spaces before `#` (PEP 8).

## assignment.md

Printing lessons:

```markdown
Write a Python program that prints `X`.

Restrictions:

- You may not use strings.
```

Unit lessons:

```markdown
Implement the `X` function.

Restrictions:
- `X` must return `Y` using the `Z` parameter.
```

- One task sentence, then an optional `Restrictions:` list.
- Files start with a `# Assignment` header, followed by a blank line.
- In unit lessons the restriction states the expected result, with `[NAME]`-style placeholders for the parts the learner must fill in.
- **Every restriction must map to at least one test.** A restriction the tests do not enforce is not a restriction; either enforce it or drop it.
- Files end with a trailing newline.

## test_code.py

Two test styles exist, matching the two kinds of lessons:

**Printing lessons** are lessons that run the learner's `main.py` as a subprocess:

```python
result = subprocess.run([sys.executable, "main.py"], capture_output=True, text=True)
```

- Assertions go against the captured stdout.
- Output tests are lenient for `print`-based lessons: case and punctuation tolerance as described in lesson 001's `## Submission` section.
- Restrictions on source code are checked by parsing `main.py` with `ast` and walking the tree, failing with the offending line number.

**Unit lessons** (functions) import the learner's code directly and test the value calls evaluate to:

```python
from main import hello_world
```

- Test inputs live in a module-level `test_cases` list of tuples; use `@pytest.mark.parametrize` over them. A function without parameters gets a plain test function instead.
- Additional edge cases go in a `validation_cases` list built with `pytest.param(..., marks=pytest.mark.validate)` and are concatenated onto `test_cases` in the parametrize call.
- Validation inputs are what enforce restrictions like "use the parameter": a hardcoded answer fails its validation case on the learner's first run, with a diagnostic.
- Tests may capture stdout with pytest's `capsys` fixture when the assignment is about printing.
- Assert exactly when the format itself is the assignment (lesson 013); otherwise stay lenient: lowercase the result and check that the required words and inputs appear in it (lessons 001, 011, 012).

Rules common to both styles:

- Restriction tests are marked `@pytest.mark.validate` (whole-program) or use validation cases with `marks=pytest.mark.validate` (unit).
- Before each assertion, print a diagnostic block: a `----` separator, the inputs, the expected result, and the actual result. Use `!r` for values that span multiple lines, so newlines and padding stay visible.
- Failure messages are lowercase and addressed to the learner: `"you may not use strings (line 3)"`.

## metadata.json

```json
{
    "difficulty": 1,
    "topic": "none"
}
```

- `difficulty`: integer in the range 1-10, giving the lesson's approximate default difficulty relative to the other lessons, judged from its reference solution as `CHALLENGES.md` describes.
- `topic`: lowercase, equal to the lesson's name, which is its directory name without the number. A lesson has exactly one topic, and its challenge belongs to that topic alone.
- 4-space indent, matching the existing files.

## Python Code Style

Applies to the code the learner sees: `starter_code.py`, `solution_code.py`, and the examples in `lesson.md`.

- Follow PEP 8.
- Always include type hints: for every parameter, for every return value, and for any variable.

```python
# Good
def foo(x: int) -> str:
    y: float = 0.0
    return ""

# Bad
def foo(x):
    y = 0.0
    return ""
```
