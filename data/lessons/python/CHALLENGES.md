# Challenge Generation

How the difficulty of a generated challenge is chosen, for the Python lessons in this directory.
The output format of a challenge (its fields, starter code, and tests) is defined by the generation prompt; this file only adds guidance on difficulty.

## How to Use This File

A challenge is always generated for one target difficulty, an integer from 1 to 10.
The target difficulty is the learner's level, rounded to a whole number.

To build the prompt for a challenge, include:

1. The section [Rules for Every Challenge](#rules-for-every-challenge).
2. Exactly one of the three difficulty sections, the one that contains the target difficulty: [1-3](#difficulty-1-3), [4-6](#difficulty-4-6), or [7-10](#difficulty-7-10).

Leave the other two difficulty sections out, so the prompt describes only the difficulty that was asked for.
A lesson's own challenge is classified the same way, from its reference solution, on the full 1-10 scale.

## Rules for Every Challenge

Difficulty is judged from the reference solution, not from the wording of the assignment.
A challenge is as hard as the code its solution needs.

Six categories make a solution harder.
Each category counts only when the task cannot be solved without it.

- **Branching paths**: conditions that split the solution into different paths, such as `if`/`elif`/`else` chains, early returns, and conditions inside loops.
- **Context switching**: code that jumps between two kinds of context, such as a `try`/`except` around other logic, or alternating between two collections or between reading and changing a value.
- **Helper functions**: parts of the solution that would clearly be cleaner as separate functions, for example a step that is needed twice.
- **Composite types**: values that combine other values: lists, tuples, dictionaries, and sets.
  A composite type is complex when it is nested, such as a list of dictionaries, when its values combine several types, or when it holds polymorphic objects, meaning objects of different classes that are handled through a shared parent class.
- **Loops and running state**: loops that update one or more running values while they run, such as a count, a sum, or a collection being built.
  Nested loops count double.
- **Edge cases**: special inputs that the task requires the solution to handle, such as an empty input, a missing key, or an invalid value.

Every solution follows the [Python code style](STYLE_GUIDE.md#python-code-style): PEP 8, with type hints on every parameter, return value, and variable.

## Difficulty 1-3

The reference solution is a couple of lines of expected code: roughly two to five lines of logic, not counting function signatures.
It stays simple in every category:

- **Branching paths**: minimal.
- **Context switching**: none.
- **Helper functions**: no benefit from introducing any.
- **Composite types**: minimal or none; at most one flat list, string, or dictionary.
- **Loops and running state**: at most one loop over one sequence, keeping track of a single value.
- **Edge cases**: at most one obvious case, such as an empty input.

Within the range:

- **1**: a direct expression or two; no condition and no loop.
- **2**: one simple condition, or one simple loop.
- **3**: a small `if`/`elif` chain, or a loop with a condition inside it.

## Difficulty 4-6

The reference solution is longer than a couple of lines and has at least one of the following:

- Multiple branching paths.
- Complex context switching, such as `try`/`except`.
- A clear benefit from introducing helper functions.
- Complex composite types, such as nested dictionaries or polymorphic objects.

Loops with running state and edge cases add to the difficulty as well.

Within the range, raise the difficulty by adding categories or by making one category harder:

- **4**: one of the categories above, used lightly.
- **5**: two of the categories above, or one of them used heavily.
- **6**: three of the categories above, or two of them used heavily.

## Difficulty 7-10

The reference solution combines multiple categories from the range 4-6 at the same time.

Within the range:

- **7**: two categories from the range 4-6, used heavily.
- **8**: three categories from the range 4-6.
- **9**: four categories from the range 4-6, with helper functions clearly needed.
- **10**: all four categories from the range 4-6, together with several edge cases and loops that keep track of multiple running values.
