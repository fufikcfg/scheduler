-- Разовые отладочные данные: scheduler seed:adhoc py_tasks_windows
-- Soak-тест Windows service на пару суток: задачи типа shell гоняют python-скрипты
-- из storage/scripts/py с разными интервалами и исходами (успех, случайные
-- падения, длинный запуск, снятие по timeout_seconds).
-- Пути в args относительные — рабочий каталог Windows service должен быть каталогом
-- приложения (каталог, в котором найдены .env/settings.xml).
-- В команде используется python.exe. У LocalSystem свой PATH: если интерпретатор не
-- находится, замените python.exe на полный путь, например C:\\Python313\\python.exe.
-- Полный путь также нужно разрешить в APP_EXECUTORS_ALLOWED, если задан allowlist.
-- Не часть схемы и не общий seed (internal/migrations/seed/) — применяется только вручную,
-- без goose-аннотаций и без таблицы версий.
-- Идемпотентно: ON CONFLICT (name) DO NOTHING позволяет применять файл повторно.
-- Согласовано с CHECK-ограничениями: interval_sec >= 0; locked_by/locked_at заданы парой.

-- Пульс каждые 5 минут: базовая проверка, что цикл планировщика жив.
INSERT INTO tasks (name, enabled, type, config, status_id,
                   interval_sec, next_run_at, updated_at, created_at)
VALUES ('adhoc-py-win-heartbeat', TRUE, 'shell',
        '{"command":"python.exe","args":["-X","utf8","storage/scripts/py/heartbeat.py","--label","soak-windows"],"timeout_seconds":30}'::jsonb,
        1,
        300, EXTRACT(EPOCH FROM NOW())::BIGINT + 10,
        EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT)
ON CONFLICT (name) DO NOTHING;

-- Псевдометрики каждые 10 минут: проверка разбора JSON-вывода глазами по task_runs.output_head.
INSERT INTO tasks (name, enabled, type, config, status_id,
                   interval_sec, next_run_at, updated_at, created_at)
VALUES ('adhoc-py-win-metrics', TRUE, 'shell',
        '{"command":"python.exe","args":["-X","utf8","storage/scripts/py/metrics.py","--series","soak-windows"],"timeout_seconds":30}'::jsonb,
        1,
        600, EXTRACT(EPOCH FROM NOW())::BIGINT + 30,
        EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT)
ON CONFLICT (name) DO NOTHING;

-- Случайные падения (~30%) каждые 15 минут: проверка переходов FAILED -> RUNNING -> SUCCESS.
INSERT INTO tasks (name, enabled, type, config, status_id,
                   interval_sec, next_run_at, updated_at, created_at)
VALUES ('adhoc-py-win-flaky', TRUE, 'shell',
        '{"command":"python.exe","args":["-X","utf8","storage/scripts/py/flaky.py","--fail-rate","0.3"],"timeout_seconds":30}'::jsonb,
        1,
        900, EXTRACT(EPOCH FROM NOW())::BIGINT + 60,
        EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT)
ON CONFLICT (name) DO NOTHING;

-- Длинный, но успешный запуск каждые 30 минут: lock живёт дольше обычного,
-- проверка, что APP_LOCK_TIMEOUT его не срывает.
INSERT INTO tasks (name, enabled, type, config, status_id,
                   interval_sec, next_run_at, updated_at, created_at)
VALUES ('adhoc-py-win-sleeper-ok', TRUE, 'shell',
        '{"command":"python.exe","args":["-X","utf8","storage/scripts/py/sleeper.py","--seconds","20","--step","5"],"timeout_seconds":60}'::jsonb,
        1,
        1800, EXTRACT(EPOCH FROM NOW())::BIGINT + 90,
        EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT)
ON CONFLICT (name) DO NOTHING;

-- Гарантированный таймаут раз в час: скрипт спит 120с, лимит 10с —
-- проверка снятия процесса по timeout_seconds и статуса FAILED.
INSERT INTO tasks (name, enabled, type, config, status_id,
                   interval_sec, next_run_at, updated_at, created_at)
VALUES ('adhoc-py-win-sleeper-timeout', TRUE, 'shell',
        '{"command":"python.exe","args":["-X","utf8","storage/scripts/py/sleeper.py","--seconds","120"],"timeout_seconds":10}'::jsonb,
        1,
        3600, EXTRACT(EPOCH FROM NOW())::BIGINT + 120,
        EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT)
ON CONFLICT (name) DO NOTHING;

-- Метрики Windows-машины каждые 30 минут: пишет отчёт в
-- out/adhoc-py-win-sysmetrics/<время>.log (режим --once: периодичность задаёт планировщик).
INSERT INTO tasks (name, enabled, type, config, status_id,
                   interval_sec, next_run_at, updated_at, created_at)
VALUES ('adhoc-py-win-sysmetrics', TRUE, 'shell',
        '{"command":"python.exe","args":["-X","utf8","storage/scripts/py/sys_metrics_windows.py","--once","--task","adhoc-py-win-sysmetrics"],"timeout_seconds":60}'::jsonb,
        1,
        1800, EXTRACT(EPOCH FROM NOW())::BIGINT + 60,
        EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT)
ON CONFLICT (name) DO NOTHING;

-- Одноразовая задача: отработает при первом же цикле и выключится (interval_sec = 0).
INSERT INTO tasks (name, enabled, type, config, status_id,
                   interval_sec, next_run_at, updated_at, created_at)
VALUES ('adhoc-py-win-oneshot', TRUE, 'shell',
        '{"command":"python.exe","args":["-X","utf8","storage/scripts/py/heartbeat.py","--label","oneshot-windows"],"timeout_seconds":30}'::jsonb,
        1,
        0, EXTRACT(EPOCH FROM NOW())::BIGINT,
        EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT)
ON CONFLICT (name) DO NOTHING;

-- Выключенная задача: не должна запускаться, пока её не включат через API.
INSERT INTO tasks (name, enabled, type, config, status_id,
                   interval_sec, next_run_at, updated_at, created_at)
VALUES ('adhoc-py-win-disabled', FALSE, 'shell',
        '{"command":"python.exe","args":["-X","utf8","storage/scripts/py/heartbeat.py","--label","disabled-windows"],"timeout_seconds":30}'::jsonb,
        5,
        300, EXTRACT(EPOCH FROM NOW())::BIGINT,
        EXTRACT(EPOCH FROM NOW())::BIGINT, EXTRACT(EPOCH FROM NOW())::BIGINT)
ON CONFLICT (name) DO NOTHING;
