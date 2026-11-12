-- +goose Up
ALTER TABLE tasks
    ADD COLUMN last_status_id INTEGER REFERENCES task_statuses (id) ON DELETE RESTRICT;

UPDATE tasks SET last_status_id = status_id WHERE status_id IN (3, 4);

UPDATE tasks SET status_id = 5 WHERE enabled = FALSE AND status_id <> 5;
UPDATE tasks SET status_id = 1 WHERE status_id IN (3, 4);

-- +goose Down
UPDATE tasks SET status_id = last_status_id
WHERE last_status_id IS NOT NULL AND status_id IN (1, 5);

ALTER TABLE tasks DROP COLUMN last_status_id;
