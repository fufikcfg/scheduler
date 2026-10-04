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
     strftime('%s', 'now'), 60, strftime('%s', 'now') + 15,
     strftime('%s', 'now'), strftime('%s', 'now')),

    ('test-bash-date', 1, 'shell',
     '{"command":"date","args":["+%Y-%m-%d %H:%M:%S"]}',
     1,
     strftime('%s', 'now'), 30, strftime('%s', 'now') + 5,
     strftime('%s', 'now'), strftime('%s', 'now')),

    ('test-oneshot-pwd', 1, 'shell',
     '{"command":"pwd"}',
     1,
     strftime('%s', 'now'), 0, strftime('%s', 'now'),
     strftime('%s', 'now'), strftime('%s', 'now')),

    ('test-failing-cmd', 1, 'shell',
     '{"command":"bash","args":["-c","echo boom >&2; exit 1"]}',
     1,
     strftime('%s', 'now'), 45, strftime('%s', 'now') + 10,
     strftime('%s', 'now'), strftime('%s', 'now')),

    ('test-short-sleep', 1, 'shell',
     '{"command":"sleep","args":["2"],"timeout_seconds":10}',
     1,
     strftime('%s', 'now'), 20, strftime('%s', 'now') + 8,
     strftime('%s', 'now'), strftime('%s', 'now')),

    ('test-workdir', 1, 'shell',
     '{"command":"bash","args":["-c","pwd"],"work_dir":"/tmp"}',
     1,
     strftime('%s', 'now'), 90, strftime('%s', 'now') + 20,
     strftime('%s', 'now'), strftime('%s', 'now'));

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
VALUES
    ('test-disabled', 0, 'shell',
     '{"command":"bash","args":["-c","echo should not run"]}',
     5,
     strftime('%s', 'now'), 15, strftime('%s', 'now'),
     strftime('%s', 'now'), strftime('%s', 'now'));

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, last_run_at, last_error,
                   updated_at, created_at, locked_by, locked_at)
VALUES
    ('test-stale-lock', 1, 'shell',
     '{"command":"bash","args":["-c","echo recovered from stale lock"]}',
     2,
     strftime('%s', 'now'), 30, strftime('%s', 'now'),
     strftime('%s', 'now') - 3600, 'worker crash',
     strftime('%s', 'now'), strftime('%s', 'now'),
     'dead-instance', strftime('%s', 'now') - 3600);

-- +goose Down
SELECT 'down SQL query';

DROP INDEX IF EXISTS idx_tasks_locked;
DROP INDEX IF EXISTS idx_tasks_ready_to_run;
DROP TABLE tasks;
DROP TABLE task_statuses;
