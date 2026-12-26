-- name: CreateTopic :one
INSERT INTO topics (name) VALUES ($1)
ON CONFLICT (name) DO UPDATE SET name = excluded.name
RETURNING *;

-- name: GetTopicByName :one
SELECT * FROM topics WHERE name = $1;

-- name: GetTopic :one
SELECT * FROM topics WHERE id = $1;
