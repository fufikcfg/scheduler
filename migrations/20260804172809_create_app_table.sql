-- +goose Up
CREATE TABLE task_statuses
(
    id   INTEGER PRIMARY KEY,
    name TEXT UNIQUE NOT NULL
);
INSERT INTO task_statuses (id, name)
VALUES (1, 'PENDING'),
       (2, 'RUNNING'),
       (3, 'SUCCESS'),
       (4, 'FAILED'),
       (5, 'DISABLED');

CREATE TABLE tasks
(
    id           BIGSERIAL PRIMARY KEY,

    name         VARCHAR NOT NULL,
    enabled      BOOLEAN NOT NULL DEFAULT TRUE,
    type         VARCHAR NOT NULL,
    config       VARCHAR,

    status_id    INTEGER NOT NULL,

    anchor_at    BIGINT NOT NULL,
    interval_sec BIGINT NOT NULL,
    next_run_at  BIGINT NOT NULL,
    last_run_at  BIGINT,
    last_error   VARCHAR,

    updated_at   BIGINT NOT NULL,
    created_at   BIGINT NOT NULL,

    locked_by    TEXT             DEFAULT NULL,
    locked_at    BIGINT           DEFAULT NULL,

    FOREIGN KEY (status_id) REFERENCES task_statuses (id) ON DELETE RESTRICT
);

CREATE UNIQUE INDEX idx_tasks_name ON tasks (name);
CREATE INDEX idx_tasks_ready_to_run ON tasks (enabled, status_id, next_run_at);
CREATE INDEX idx_tasks_locked ON tasks (locked_by, locked_at);

-- +goose Down
DROP INDEX IF EXISTS idx_tasks_locked;
DROP INDEX IF EXISTS idx_tasks_ready_to_run;
DROP INDEX IF EXISTS idx_tasks_name;
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS task_statuses;
