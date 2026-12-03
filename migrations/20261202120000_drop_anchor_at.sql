-- +goose Up
-- anchor_at записывалась при создании задачи, но нигде не читалась (REFACTORING §5.1).
ALTER TABLE tasks DROP COLUMN anchor_at;

-- +goose Down
ALTER TABLE tasks ADD COLUMN anchor_at BIGINT NOT NULL DEFAULT 0;
ALTER TABLE tasks ALTER COLUMN anchor_at DROP DEFAULT;
