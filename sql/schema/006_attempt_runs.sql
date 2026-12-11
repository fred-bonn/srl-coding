-- +goose Up
ALTER TABLE user_reviews ADD COLUMN run_count INT NOT NULL DEFAULT 0;

-- +goose Down
ALTER TABLE user_reviews DROP COLUMN run_count;
