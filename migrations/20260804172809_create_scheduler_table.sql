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

CREATE INDEX idx_tasks_ready_to_run ON tasks (enabled, status_id, next_run_at);
CREATE INDEX idx_tasks_locked ON tasks (locked_by, locked_at);

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
VALUES
    ('test-bash-echo', TRUE, 'shell',
     '{"command":"bash","args":["-c","echo hello from bash $(date +%T)"]}',
     1,
     EXTRACT(EPOCH FROM NOW())::BIGINT, 60, EXTRACT(EPOCH FROM NOW())::BIGINT + 15,
     EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT),

    ('test-bash-date', TRUE, 'shell',
     '{"command":"date","args":["+%Y-%m-%d %H:%M:%S"]}',
     1,
     EXTRACT(EPOCH FROM NOW())::BIGINT, 30, EXTRACT(EPOCH FROM NOW())::BIGINT + 5,
     EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT),

    ('test-oneshot-pwd', TRUE, 'shell',
     '{"command":"pwd"}',
     1,
     EXTRACT(EPOCH FROM NOW())::BIGINT, 0, EXTRACT(EPOCH FROM NOW())::BIGINT,
     EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT),

    ('test-failing-cmd', TRUE, 'shell',
     '{"command":"bash","args":["-c","echo boom >&2; exit 1"]}',
     1,
     EXTRACT(EPOCH FROM NOW())::BIGINT, 45, EXTRACT(EPOCH FROM NOW())::BIGINT + 10,
     EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT),

    ('test-short-sleep', TRUE, 'shell',
     '{"command":"sleep","args":["2"],"timeout_seconds":10}',
     1,
     EXTRACT(EPOCH FROM NOW())::BIGINT, 20, EXTRACT(EPOCH FROM NOW())::BIGINT + 8,
     EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT),

    ('test-workdir', TRUE, 'shell',
     '{"command":"bash","args":["-c","pwd"],"work_dir":"/tmp"}',
     1,
     EXTRACT(EPOCH FROM NOW())::BIGINT, 90, EXTRACT(EPOCH FROM NOW())::BIGINT + 20,
     EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT);

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
VALUES
    ('test-disabled', FALSE, 'shell',
     '{"command":"bash","args":["-c","echo should not run"]}',
     5,
     EXTRACT(EPOCH FROM NOW())::BIGINT, 15, EXTRACT(EPOCH FROM NOW())::BIGINT,
     EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT);

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, last_run_at, last_error,
                   updated_at, created_at, locked_by, locked_at)
VALUES
    ('test-stale-lock', TRUE, 'shell',
     '{"command":"bash","args":["-c","echo recovered from stale lock"]}',
     2,
     EXTRACT(EPOCH FROM NOW())::BIGINT, 30, EXTRACT(EPOCH FROM NOW())::BIGINT,
     EXTRACT(EPOCH FROM NOW())::BIGINT - 3600, 'worker crash',
     EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT,
     'dead-instance', EXTRACT(EPOCH FROM NOW())::BIGINT - 3600);

-- +goose Down
SELECT 'down SQL query';

DROP INDEX IF EXISTS idx_tasks_locked;
DROP INDEX IF EXISTS idx_tasks_ready_to_run;
DROP TABLE tasks;
DROP TABLE task_statuses;
