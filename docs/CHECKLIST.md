# Чеклист развития scheduler

Принцип: сначала простое и рабочее, потом адаптация под стандарты (REST API, безопасность, хранение логов).  
Приоритет внутри этапов — по возрастанию сложности.

---

## Сделано

| # | Задача | Описание |
|---|---|---|
| 1 | `enabled` при создании | `POST /tasks` принимает `enabled` (default `true`); `false` → `DISABLED`, не в heap. |
| 2 | Рефактор handler result | `TaskExecution` + `Status` (`statuses.StatusID`) вместо `Success bool`. |
| 3 | Lock identity | Claim: `scheduler`; после start: `worker-{id}`; обрезка `APP_KEY` убрана. |
| 4 | Graceful stop | wait scheduler/sync → workers (queue) → drain observer → pool. |
| 5 | REST API | Envelope `status`/`data`, camelCase, пагинация `limit`/`offset`/`meta`, `fields=`. |
| 6 | Auth API | `X-PRIVATE-TOKEN` + `APP_ALLOW_IP` (пустые → 401 / deny-all 403). |
| 7 | Хранение логов | api/runtime файлы, ротация по дню и `LOGGER_MAX_SIZE_MB`, формат `[date][Level]: message = … \| key = val`. Имя файла: `YYYY-MM-DD_HH-MM-SS_<app>_<pid>_api\|runtime.log`. |
| 12 | Миграции / create-db | `scheduler migrate up` / `seed` (embed + goose library); seed в `internal/migrations/seed/`. |
| 15 | Идемпотентный create | Уникальный `name` (+ `UNIQUE INDEX idx_tasks_name`). Повторный `POST /tasks` возвращает существующую задачу. |

---

## Будущее

| # | Задача | Сложность | Статус | Описание |
|---|---|---|---|---|
| 8 | Health + CLI | низкая–средняя | todo | `GET /health` / `/ready`, позже CLI. |
| 9 | Усечение stdout/stderr | средняя | todo | Лимит output в лог и `last_error`. |
| 10 | Env в shell-задачах | средняя | todo | `env` в config. Служба (часто LocalSystem) даёт свой PATH; без `env` задача его наследует. |
| 11 | Retry / backoff | средняя | todo | Политика повторов после fail. |
| 13 | Структурированные ошибки выполнения | средняя | todo | Exit code, duration, truncated output. |
| 14 | UI + лимиты list | средняя–высокая | todo | UI поверх уже готовой пагинации API. |
| 16 | Failed oneshot | низкая | skip/watch | Маловероятны; при появлении — disable при fail. |
| 17 | Shell privilege | средняя | todo | Отдельные права/флаг для shell-задач. |

---

## Далёкое будущее

| # | Задача | Сложность | Статус | Описание |
|---|---|---|---|---|
| 18 | Dry-run / validate-only | низкая | todo | Проверка config без записи. |
| 19 | Prometheus | высокая | todo | Метрики очереди/worker/duration. |
| 20 | Cron-расписания | средняя | skip? | «Каждый день в 03:00» вместо только `intervalSec`; пока interval достаточно. |

---

## Не делаем / отложено

| Тема | Решение |
|---|---|
| Интеграционные тесты с Postgres | Пока нет. Юнит-тесты есть в `tests/`, запуск: `make test`. Куда расти — [IDEAS.md](IDEAS.md). |
| Несколько инстансов | Не планируется; lock → `worker-{id}`. |
| Trust `X-Forwarded-For` | IP только из `RemoteAddr`. |

---

## Порядок работ

1. ~~enabled на create~~  
2. ~~handler statuses~~  
3. ~~locked_by = worker_id~~  
4. ~~graceful stop~~  
5. ~~логи~~  
6. ~~REST + auth~~  
7. Остальное из «Будущее» по потребности (лимит output задач — #9)  
