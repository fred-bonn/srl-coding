# srl-coding

**Spaced repetition learning for coding.**

## The idea

A user starts a learning process and is given a coding challenge for a
topic — for example `"printing"` or `"addition"`.

## The flow

```
start
  │
  ▼
topic introduced for the first time
  │
  ▼
static challenge for that topic          (always the same, first introduction only)
  │
  ▼
spaced repetition schedules the topic's next review
  │
  ▼
review challenge for the topic           (freshly generated
  │                                       or fetched from the
  └──────────────▶ back to scheduling    challenge database)
```

In short:

1. **Start** — the user begins the learning process.
2. **First introduction** — each topic has a static challenge that is always
   given when the topic is first introduced.
3. **Review** — spaced repetition decides when the topic is presented to the
   user again, as a generated challenge: either freshly generated, or fetched
   from the database of existing challenges.

## Setup

Prerequisites: Go 1.27, a PostgreSQL database, and Docker (learner code
executes in throwaway containers).

```
make setup
```

On a fresh checkout this creates `.env` from `.env.example` — fill in
`DATABASE_URL` and re-run. A complete run installs the goose migration
tool, builds the server and both clients into `bin/`, and applies the
migrations.

Optionally add `OPENCODE_API_KEY` or `OPENROUTER_API_KEY` to `.env` to
enable challenge generation; with neither key, reviews reuse existing
challenges. `make seed` resets the content tables and users.

Run the server:

```
make serve
```

`make serve` loads `.env` into the server's environment itself — the
launching shell needs nothing. The server listens on `:8080` (`ADDR` to
change), syncs the lessons into the database at boot, and prepares the
sandbox image on first use.

## API

The server lives in `cmd/server` and speaks plain JSON over HTTP, built on
the standard library. Set `DATABASE_URL` to connect to Postgres. `ADDR`
overrides the listen address (default `:8080`), `LESSONS_DIR` the lesson
content (default `data/lessons/python`), and `TEST_USERS` a comma-separated
list of emails whose accounts jump instantly to the next breakpoint instead
of waiting for the next calendar day.

Login issues a session token, valid for 30 days. Every learning endpoint
requires it in the `Authorization` header. Errors are JSON: every non-2xx
response carries `{"error": "<message>"}`.

Review challenges are matched to the learner's level and the pool keeps
growing with use: selection prefers the unseen challenge whose estimated
difficulty is closest to the learner's level (blending the challenge's
authored difficulty with its observed pass rate), and there is always a
chance of generating a fresh one instead — distinct from the challenges
that already exist for the topic. Generated challenges come from an LLM:
set `OPENCODE_API_KEY` or `OPENROUTER_API_KEY` to enable generation.
Without a key, reviews reuse existing challenges.

Run and submit execute the shipped code server-side against the
challenge's private tests, in a throwaway Docker container: no network,
read-only filesystem, non-root user, memory and process caps, and a
wall-clock kill. The `srlcode-runner` image (Python + pytest) is built
automatically at startup. Concurrent executions are capped globally and
per user. Without a Docker daemon the server falls back to an
unsandboxed subprocess runner and says so at boot.

A day's work is one lesson plus the queue of topics due that day. The
lesson's topic is introduced into the queue the first time the lesson is
shown, and an open attempt is prepared for every due topic, so the day
arrives fully assembled. Submitting the lesson's challenge successfully
completes the lesson itself; a failed submit reveals the reference
solution but leaves the lesson open — the same challenge is re-served
for a retry, and the topic's schedule is untouched. When the lesson is completed and the queue is empty,
the next breakpoint is reached: real users get the next day's lesson on
the next calendar day, test users immediately.

- POST /auth/register: Creates a user account.
  - Input: JSON with the following fields:
    ```
    {
        email: <String: user email>,
        password: <String: at least 8 characters>,
    }
    ```
  - Headers:
    - `Content-Type: application/json`
  - Response: `201` with the following fields:
    ```
    {
        id: <String: user ID>,
        email: <String: user email>,
    }
    ```
  - Response Headers:
    - `Content-Type: application/json`
  - Status Codes:
    - `201`: Account created.
    - `400`: Invalid JSON body, invalid email, or password too short.
    - `405`: Wrong method.
    - `409`: Email already registered.

- POST /auth/login: Logs in and returns a session token.
  - Input: JSON with the following fields:
    ```
    {
        email: <String: user email>,
        password: <String: the account password>,
    }
    ```
  - Headers:
    - `Content-Type: application/json`
  - Response: `200` with the following fields:
    ```
    {
        token: <String: session token, valid 30 days>,
    }
    ```
  - Response Headers:
    - `Content-Type: application/json`
  - Status Codes:
    - `200`: Login succeeded.
    - `400`: Invalid JSON body.
    - `401`: Wrong email or password.
    - `405`: Wrong method.

- GET /today: Returns the day's work: the current lesson, the queue of due
  topics, and any open attempts with their saved code.
  - Input: None.
  - Headers:
    - `Authorization: Bearer <token>`
  - Response: `200` with the following fields:
    ```
    {
        lesson: <Object|null: current lesson, null when today's lesson is
            already completed or the curriculum is done>,
            {
                id: <String: lesson ID, e.g. "python-001-printing">,
                number: <Number: position in the curriculum>,
                content: <String: lesson markdown>,
                assignment: <String: assignment text>,
                challenge_id: <String: intro challenge ID>,
            },
        queue: <Array: topics due today and not yet done>,
            {
                topic_id: <String: topic ID>,
                name: <String: topic name>,
            },
        open_attempts: <Array: ready challenges for the day, one per due
            topic, none completed yet>,
            {
                id: <String: attempt ID>,
                challenge_id: <String: challenge ID>,
                assignment: <String: assignment text>,
                code: <String: last saved editor state>,
                lesson_content: <String: the lesson.md of the
                    challenge's topic, as a refresher>,
            },
        done_for_today: <Boolean: no work left today>,
        curriculum_done: <Boolean: every lesson completed>,
    }
    ```
  - Response Headers:
    - `Content-Type: application/json`
  - Status Codes:
    - `200`: Today's work returned.
    - `401`: Missing, invalid, or expired session token.
    - `405`: Wrong method.

- POST /attempts: Presents a challenge and starts an attempt. If an open
  attempt already exists, it is returned unchanged, so this is also the
  resume entry point. Exactly one of `challenge_id` or `topic_id` selects
  the challenge: `challenge_id` uses that exact challenge (the lesson
  flow); `topic_id` picks a challenge for the topic due today — the
  lesson's static challenge on first introduction, otherwise the unseen
  pool challenge closest to the learner's level, with a chance of a
  freshly generated one instead (growing the pool), or a previously
  seen one when no generator is configured.
  - Input: JSON with the following fields (exactly one is required):
    ```
    {
        challenge_id: <String: ID of an assigned challenge>,
        topic_id: <String: ID of a topic due today>,
    }
    ```
  - Headers:
    - `Content-Type: application/json`
    - `Authorization: Bearer <token>`
  - Response: `201` with the following fields:
    ```
    {
        id: <String: attempt ID>,
        challenge_id: <String: challenge ID>,
        assignment: <String: assignment text>,
        code: <String: current editor state, starts as the starter code>,
    }
    ```
  - Response Headers:
    - `Content-Type: application/json`
  - Status Codes:
    - `201`: Attempt created (or the open one returned).
    - `400`: Invalid JSON body, both or neither of `challenge_id` and
      `topic_id`, or an invalid ID.
    - `401`: Missing, invalid, or expired session token.
    - `403`: Challenge is neither today's lesson's nor linked to a topic
      due today, or the topic is not due today.
    - `404`: No challenge with this ID.
    - `405`: Wrong method.

- PUT /attempts/{id}/code: Saves the current editor state of an open
  attempt, enabling AFK resumes.
  - Input: JSON with the following fields:
    ```
    {
        code: <String: current editor state>,
    }
    ```
  - Headers:
    - `Content-Type: application/json`
    - `Authorization: Bearer <token>`
  - Response: `204`, no body.
  - Response Headers: None required.
  - Status Codes:
    - `204`: Code saved.
    - `400`: Invalid JSON body or invalid attempt ID.
    - `401`: Missing, invalid, or expired session token.
    - `404`: No such attempt for this user.
    - `405`: Wrong method.
    - `409`: Attempt already completed.

- POST /attempts/{id}/run: Executes the shipped code against the
  challenge's tests and returns the report as debug feedback. The tests
  themselves are private and never leave the server. The attempt stays
  open; runs are free and repeatable. The shipped code is saved as the
  attempt's state.
  - Input: JSON with the following fields:
    ```
    {
        code: <String: current editor state>,
    }
    ```
  - Headers:
    - `Content-Type: application/json`
    - `Authorization: Bearer <token>`
  - Response: `200` with the following fields:
    ```
    {
        passed: <Boolean: whether all tests passed>,
        output: <String: test output, the debug report>,
        timeout: <Boolean: whether execution hit the wall-clock limit>,
    }
    ```
  - Response Headers:
    - `Content-Type: application/json`
  - Status Codes:
    - `200`: Code executed, report returned.
    - `400`: Invalid JSON body or invalid attempt ID.
    - `401`: Missing, invalid, or expired session token.
    - `404`: No such attempt for this user.
    - `405`: Wrong method.
    - `409`: Attempt already submitted.

- POST /attempts/{id}/submit: Executes the shipped code against the
  challenge's tests and finishes the attempt: `correct` is derived from
  the test result, the challenge's topic is rescheduled, and the
  solution code is revealed. The shipped code is saved as the attempt's
  state.
  - Input: JSON with the following fields:
    ```
    {
        code: <String: current editor state>,
        duration_seconds: <Number: active solving time in seconds>,
    }
    ```
  - Headers:
    - `Content-Type: application/json`
    - `Authorization: Bearer <token>`
  - Response: `200` with the following fields:
    ```
    {
        passed: <Boolean: whether all tests passed>,
        output: <String: test output, the debug report>,
        timeout: <Boolean: whether execution hit the wall-clock limit>,
        solution_code: <String: a correct/alternative solution>,
    }
    ```
  - Response Headers:
    - `Content-Type: application/json`
  - Status Codes:
    - `200`: Code executed, attempt finished.
    - `400`: Invalid JSON body or invalid attempt ID.
    - `401`: Missing, invalid, or expired session token.
    - `404`: No such attempt for this user.
    - `405`: Wrong method.
    - `409`: Attempt already submitted.

A full day's flow with `curl`:

```bash
curl -X POST localhost:8080/auth/register \
    -H 'Content-Type: application/json' \
    -d '{"email":"me@example.com","password":"password123"}'

TOKEN=$(curl -s -X POST localhost:8080/auth/login \
    -H 'Content-Type: application/json' \
    -d '{"email":"me@example.com","password":"password123"}' | jq -r .token)

# fetch today's work and grab the lesson's intro challenge
curl -s localhost:8080/today -H "Authorization: Bearer $TOKEN"

# start the attempt, run until green, then submit
ATTEMPT=$(curl -s -X POST localhost:8080/attempts \
    -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
    -d '{"challenge_id":"<challenge_id from /today>"}')
ID=$(echo "$ATTEMPT" | jq -r .id)

curl -s -X POST localhost:8080/attempts/$ID/run \
    -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
    -d '{"code":"print(\"Hello, World!\")"}'

curl -s -X POST localhost:8080/attempts/$ID/submit \
    -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
    -d '{"code":"print(\"Hello, World!\")","duration_seconds":120}'

# the submit completed the lesson, so /today now shows no lesson (or,
# for test users, the next lesson immediately)
curl -s localhost:8080/today -H "Authorization: Bearer $TOKEN"
```

## CLI

`cmd/cli` is a thin client for the API above. Point it at a running
server with `SRL_ADDR` (default `http://localhost:8080`); the session
token is stored in `SRL_SESSION` (default `~/.config/srlcode/session`).

`login` fetches the day after authenticating: the lesson text and one
ready challenge per due topic. Each challenge gets a local solve file
(`SRL_WORKDIR`, default `~/.config/srlcode/work`) and a solve-session
entry (`SRL_STATE`, default `~/.config/srlcode/state.json`) tracking
active solving time.

```bash
go run ./cmd/cli register me@example.com password123
go run ./cmd/cli login me@example.com password123   # day arrives here
go run ./cmd/cli start <attempt_id>                 # $EDITOR opens; the
                                                    # timer runs while it
                                                    # is open, pauses on exit
go run ./cmd/cli run <attempt_id>                   # run the current code
go run ./cmd/cli submit <attempt_id>                # submit; accumulated
                                                    # active seconds are
                                                    # sent as duration
go run ./cmd/cli day                                 # resync; test users jump
```

Responses are printed as indented JSON; errors as `status: body`.

## TUI

`cmd/tui` is the terminal client for learners:

```
go run ./cmd/tui
```

Register and log in (`ctrl+t` toggles between the two), and the day's
work arrives in two sections: the lesson of the day, then the
challenges the spaced repetition produced (the lesson's own challenge
is part of the lesson, not a separate item). When the lessons are
exhausted the section says so and the formatting stays. Opening an item shows the lesson and assignment rendered as
markdown. `s` opens the challenge's starter code in `$EDITOR` — the
timer runs while the editor process is open, and run and submit are
available; closing the editor greys them out until `s` resumes it. `r`
runs the code against the hidden tests and shows the report, and `u`
submits it — submitting the lesson's challenge completes the lesson.
In
challenge reviews the assignment comes first and the topic's lesson is
folded away behind `e` as an expandable refresher.

The TUI shares `SRL_ADDR`, `SRL_SESSION`, `SRL_STATE`, `SRL_WORKDIR`,
and `EDITOR` with the CLI, so the two clients are interchangeable.

## Testing

Unit tests need neither a database nor Docker:

```
make seed   # optional: fresh content and users, for a from-scratch walk
go test ./...
```

The curriculum harness walks a test user through every lesson against
a real server and the Docker sandbox, submitting each challenge's
reference solution and reporting every failure:

```
make curriculum-test
```

It boots its own server with a scrubbed environment — no generator API
keys — so no LLM is called and no credits are spent; reviews reuse
existing challenges. The walk finishes after the last lesson's first
review day and exits non-zero if any reference solution fails.
