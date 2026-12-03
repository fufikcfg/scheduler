-- Разовые отладочные данные: scheduler seed:adhoc fix_tasks
-- Не часть схемы и не общий seed (internal/migrations/seed/) — применяется только вручную,
-- без goose-аннотаций и без таблицы версий.
-- Идемпотентно: ON CONFLICT (name) DO NOTHING позволяет применять файл повторно.
-- Согласовано с CHECK-ограничениями: interval_sec >= 0; locked_by/locked_at заданы парой.

INSERT INTO tasks (name, enabled, type, config, status_id,
                   interval_sec, next_run_at, updated_at, created_at)
VALUES ('adhoc-shell-echo', TRUE, 'shell',
        '{"command":"echo","args":["adhoc seed ok"]}'::jsonb,
        1,
        300, EXTRACT(EPOCH FROM NOW())::BIGINT + 30,
        EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT)
ON CONFLICT (name) DO NOTHING;

INSERT INTO tasks (name, enabled, type, config, status_id,
                   interval_sec, next_run_at, updated_at, created_at,
                   locked_by, locked_at)
VALUES ('adhoc-locked-example', TRUE, 'shell',
        '{"command":"sleep","args":["1"],"timeout_seconds":5}'::jsonb,
        2,
        600, EXTRACT(EPOCH FROM NOW())::BIGINT + 3600,
        EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT,
        'adhoc-debug', EXTRACT(EPOCH FROM NOW())::BIGINT)
ON CONFLICT (name) DO NOTHING;
