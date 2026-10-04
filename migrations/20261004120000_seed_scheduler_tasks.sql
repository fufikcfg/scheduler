-- +goose Up
-- Набор задач для проверки планировщика.
-- NOT EXISTS позволяет догнать БД, где начальная миграция уже применена без этих строк.

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-bash-echo', 1, 'shell',
       '{"command":"bash","args":["-c","echo hello from bash $(date +%T)"]}',
       1,
       strftime('%s', 'now'), 60, strftime('%s', 'now') + 15,
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-bash-echo');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-bash-date', 1, 'shell',
       '{"command":"date","args":["+%Y-%m-%d %H:%M:%S"]}',
       1,
       strftime('%s', 'now'), 30, strftime('%s', 'now') + 5,
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-bash-date');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-oneshot-pwd', 1, 'shell',
       '{"command":"pwd"}',
       1,
       strftime('%s', 'now'), 0, strftime('%s', 'now'),
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-oneshot-pwd');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-failing-cmd', 1, 'shell',
       '{"command":"bash","args":["-c","echo boom >&2; exit 1"]}',
       1,
       strftime('%s', 'now'), 45, strftime('%s', 'now') + 10,
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-failing-cmd');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-short-sleep', 1, 'shell',
       '{"command":"sleep","args":["2"],"timeout_seconds":10}',
       1,
       strftime('%s', 'now'), 20, strftime('%s', 'now') + 8,
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-short-sleep');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-workdir', 1, 'shell',
       '{"command":"bash","args":["-c","pwd"],"work_dir":"/tmp"}',
       1,
       strftime('%s', 'now'), 90, strftime('%s', 'now') + 20,
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-workdir');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-disabled', 0, 'shell',
       '{"command":"bash","args":["-c","echo should not run"]}',
       5,
       strftime('%s', 'now'), 15, strftime('%s', 'now'),
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-disabled');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, last_run_at, last_error,
                   updated_at, created_at, locked_by, locked_at)
SELECT 'test-stale-lock', 1, 'shell',
       '{"command":"bash","args":["-c","echo recovered from stale lock"]}',
       2,
       strftime('%s', 'now'), 30, strftime('%s', 'now'),
       strftime('%s', 'now') - 3600, 'worker crash',
       strftime('%s', 'now'), strftime('%s', 'now'),
       'dead-instance', strftime('%s', 'now') - 3600
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-stale-lock');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-echo-reschedule', 1, 'shell',
       '{"command":"bash","args":["-c","echo reschedule $(date +%T)"]}',
       1,
       strftime('%s', 'now'), 15, strftime('%s', 'now') + 3,
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-echo-reschedule');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-true-interval', 1, 'shell',
       '{"command":"true"}',
       1,
       strftime('%s', 'now'), 45, strftime('%s', 'now') + 6,
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-true-interval');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-printf-args', 1, 'shell',
       '{"command":"printf","args":["%s %s\n","scheduler","ok"],"timeout_seconds":5}',
       1,
       strftime('%s', 'now'), 40, strftime('%s', 'now') + 4,
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-printf-args');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'test-http-get-example', 1, 'http',
       '{"url":"https://example.com","method":"GET","headers":{"Accept":"text/html"},"timeout_seconds":20,"expected_statuses":[200]}',
       1,
       strftime('%s', 'now'), 180, strftime('%s', 'now') + 12,
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'test-http-get-example');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'example-yii-command', 0, 'http',
       '{"url":"http://127.0.0.1:8081/api/scheduler/run","method":"POST","headers":{"Accept":"application/json","Content-Type":"application/json","Authorization":"Bearer change-me"},"timeout_seconds":30,"expected_statuses":[200,202],"body":{"command":"hello/index","params":[]}}',
       5,
       strftime('%s', 'now'), 60, strftime('%s', 'now'),
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'example-yii-command');

INSERT INTO tasks (name, enabled, type, config, status_id,
                   anchor_at, interval_sec, next_run_at, updated_at, created_at)
SELECT 'example-yii-command-short', 0, 'http',
       '{"url":"http://127.0.0.1:8081/api/scheduler/run","method":"POST","headers":{"Authorization":"Bearer change-me"},"command":"order/sync","params":["--limit=10"],"timeout_seconds":30,"expected_statuses":[200,202]}',
       5,
       strftime('%s', 'now'), 120, strftime('%s', 'now'),
       strftime('%s', 'now'), strftime('%s', 'now')
WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE name = 'example-yii-command-short');

-- +goose Down
DELETE FROM tasks
WHERE name IN (
    'test-bash-echo',
    'test-bash-date',
    'test-oneshot-pwd',
    'test-failing-cmd',
    'test-short-sleep',
    'test-workdir',
    'test-disabled',
    'test-stale-lock',
    'test-echo-reschedule',
    'test-true-interval',
    'test-printf-args',
    'test-http-get-example',
    'example-yii-command',
    'example-yii-command-short'
);
