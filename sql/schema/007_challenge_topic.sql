-- +goose Up
ALTER TABLE challenges ADD COLUMN topic_id UUID NOT NULL REFERENCES topics(id) ON DELETE CASCADE;
DROP TABLE challenge_topics;

-- +goose Down
CREATE TABLE challenge_topics (
    challenge_id UUID NOT NULL REFERENCES challenges(id) ON DELETE CASCADE,
    topic_id UUID NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
    PRIMARY KEY (challenge_id, topic_id)
);
ALTER TABLE challenges DROP COLUMN topic_id;
