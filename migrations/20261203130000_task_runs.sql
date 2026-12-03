-- +goose Up
CREATE TABLE task_runs
(
    id            BIGSERIAL PRIMARY KEY,

    task_id       BIGINT NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,

    -- unix-секунды, как колонки tasks; TIMESTAMPTZ осознанно не вводим (см. §7.5)
    started_at    BIGINT,
    finished_at   BIGINT NOT NULL,

    -- строка, а не ссылка на task_statuses: INTERRUPTED — статус запуска,
    -- но не состояние задачи
    status        VARCHAR NOT NULL CHECK (status IN ('SUCCESS', 'FAILED', 'INTERRUPTED')),

    error_message VARCHAR,
    output_head   VARCHAR
);

CREATE INDEX idx_task_runs_task_id ON task_runs (task_id, id DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_task_runs_task_id;
DROP TABLE IF EXISTS task_runs;
