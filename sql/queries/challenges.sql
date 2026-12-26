-- name: CreateChallenge :one
INSERT INTO challenges (
    topic_id,
    assignment,
    start_code,
    test_code,
    solution_code,
    difficulty
) VALUES (
    $1, $2, $3, $4, $5, $6
)
RETURNING *;

-- name: GetChallenge :one
SELECT * FROM challenges WHERE id = $1;

-- name: UpdateChallengeContent :exec
UPDATE challenges SET
    assignment = $2,
    start_code = $3,
    test_code = $4,
    solution_code = $5,
    difficulty = $6,
    updated_at = now()
WHERE id = $1;

-- name: ListChallengesForTopic :many
SELECT c.* FROM challenges c
WHERE c.topic_id = $1
ORDER BY c.created_at DESC;

-- name: ListUnseenChallengesForTopic :many
SELECT c.* FROM challenges c
LEFT JOIN user_reviews ur ON ur.challenge_id = c.id AND ur.user_id = $1
WHERE c.topic_id = $2 AND ur.id IS NULL;
