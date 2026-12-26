# Challenge Generation Prompt

Prompt for generating Python coding challenges with an LLM. Pass the example
outputs in the `samples/` directory alongside them as few-shot samples.

A challenge is generated for exactly one topic and enforces nothing but that
topic: the learner must use it, and every other design decision is theirs.

---

Generate a Python coding challenge about: **{TOPIC}**

Using {TOPIC} is the only thing the challenge may require from the learner;
every other design decision is theirs. Neither the assignment nor the tests
may require, suggest, or favor any helper function, data structure,
algorithm, or approach beyond {TOPIC}.

The example outputs demonstrate format, structure, and style only. Produce a
challenge clearly distinct from every example: different function and class
names, a different scenario and domain, and different edge cases. Never reuse
an example's names, input data, or story.

Respond with a single JSON object and nothing else, following the structure
of the example outputs:

- `assignment` (string): instructions for the learner. State the required
  behaviour, including any special return values and edge cases, and state
  that {TOPIC} must be used. Do not reveal or suggest the solution: name no
  helper function, data structure, algorithm, or library function beyond the
  topic.
- `starter_code` (string): valid, runnable Python. The function or class the
  tests call is a stub with its final signature, parameter names, and type
  hints, and `pass` as the body; already-implemented parts (e.g. `__init__`)
  stay working. Add nothing that the tests do not call, such as stubs for
  helper functions. No hints or comments.
- `test_code` (string): a pytest suite importing from `main`, split into
  `test_cases` (2-3 short, typical free checks) and `validation_cases`
  (exactly 2, at least one an edge case). Both kinds run on every free
  run and every submission; the submission decides when the topic is
  reviewed. Cover expected exceptions in a separate free test
  with `pytest.raises`, and printing functions with `capsys` using soft,
  case-insensitive containment checks instead of exact matches. It may
  only rely on `pytest`, the Python standard library, and `main`.
  The tests enforce two things and nothing else: the required behaviour,
  and the use of {TOPIC}. When the inputs or the required result already
  force the topic, for example a dictionary that must be returned or an
  exception that must be raised, the behaviour tests are enough. Otherwise
  add one more free test marked `@pytest.mark.validate` that parses
  `main.py` with `ast` and fails with a lowercase message to the learner
  when the topic is missing from the code.
- `solution_code` (string): a complete, correct implementation whose
  signatures match `starter_code` exactly. It must be a drop-in replacement
  for `main.py` that makes every test pass, and `test_code` must never
  import from or reference it.
- `difficulty` (integer): how hard the challenge is for a beginner-to-
  intermediate learner, from 1 (easiest) to 10 (hardest).

Output raw JSON only - no markdown fences, no commentary.
