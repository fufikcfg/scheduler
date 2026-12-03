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
    id             BIGSERIAL PRIMARY KEY,

    name           VARCHAR NOT NULL,
    enabled        BOOLEAN NOT NULL DEFAULT TRUE,
    type           VARCHAR NOT NULL,
    -- Валидность JSON гарантирует БД; NULL означает «конфига нет».
    config         JSONB,

    status_id      INTEGER NOT NULL,
    last_status_id INTEGER,

    -- 0 — одноразовая задача; отрицательный интервал не имеет смысла.
    interval_sec   BIGINT  NOT NULL,
    next_run_at    BIGINT  NOT NULL,
    last_run_at    BIGINT,
    last_error     VARCHAR,

    updated_at     BIGINT  NOT NULL,
    created_at     BIGINT  NOT NULL,

    locked_by      TEXT DEFAULT NULL,
    locked_at      BIGINT DEFAULT NULL,

    CONSTRAINT chk_tasks_config_object CHECK (config IS NULL OR jsonb_typeof(config) = 'object'),
    CONSTRAINT chk_tasks_interval_sec_nonneg CHECK (interval_sec >= 0),
    -- Блокировка целостна, только когда locked_by и locked_at заданы (или сняты) вместе.
    CONSTRAINT chk_tasks_lock_pair CHECK ((locked_by IS NULL) = (locked_at IS NULL)),

    FOREIGN KEY (status_id) REFERENCES task_statuses (id) ON DELETE RESTRICT,
    FOREIGN KEY (last_status_id) REFERENCES task_statuses (id) ON DELETE RESTRICT
);

CREATE UNIQUE INDEX idx_tasks_name ON tasks (name);
CREATE INDEX idx_tasks_ready_to_run ON tasks (enabled, status_id, next_run_at);
CREATE INDEX idx_tasks_locked ON tasks (locked_by, locked_at);

CREATE TABLE task_runs
(
    id            BIGSERIAL PRIMARY KEY,

    task_id       BIGINT  NOT NULL REFERENCES tasks (id) ON DELETE CASCADE,

    -- unix-секунды, как колонки tasks; TIMESTAMPTZ осознанно не вводим (см. §7.5)
    started_at    BIGINT,
    finished_at   BIGINT  NOT NULL,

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
DROP INDEX IF EXISTS idx_tasks_locked;
DROP INDEX IF EXISTS idx_tasks_ready_to_run;
DROP INDEX IF EXISTS idx_tasks_name;
DROP TABLE IF EXISTS tasks;
DROP TABLE IF EXISTS task_statuses;
