-- TODO: Подумать еще над пакетом миграций и их реализацией
-- TODO: Переименовать на какой нибудь create_app
-- +goose Up
SELECT 'up SQL query';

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
    id           INTEGER PRIMARY KEY,

    name         VARCHAR NOT NULL,
    enabled      INTEGER NOT NULL DEFAULT 1,
    type         VARCHAR NOT NULL,
    config       VARCHAR,

    status_id    INTEGER NOT NULL,

    anchor_at    INTEGER NOT NULL,
    interval_sec INTEGER NOT NULL,
    next_run_at  INTEGER NOT NULL,
    last_run_at  INTEGER,
    last_error   VARCHAR,

    updated_at   INTEGER NOT NULL,
    created_at   INTEGER NOT NULL,

    locked_by    TEXT             DEFAULT NULL,
    locked_at    INTEGER          DEFAULT NULL,

    FOREIGN KEY (status_id) REFERENCES task_statuses (id) ON DELETE RESTRICT
);

CREATE INDEX idx_tasks_ready_to_run ON tasks (enabled, status_id, next_run_at);
CREATE INDEX idx_tasks_locked ON tasks (locked_by, locked_at);

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
VALUES
    ('test-bash-echo', 1, 'shell',
     '{"command":"bash","args":["-c","echo hello from bash $(date +%T)"]}',
     1,
     strftime('%s', 'now'), 60, strftime('%s', 'now') + 60,
     strftime('%s', 'now'), strftime('%s', 'now'));

-- +goose Down
SELECT 'down SQL query';

DROP INDEX IF EXISTS idx_tasks_locked;
DROP INDEX IF EXISTS idx_tasks_ready_to_run;
DROP TABLE tasks;
DROP TABLE task_statuses;
