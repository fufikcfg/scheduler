# План рефакторинга

Исходное ревью — коммит `7816510`. Этот текст сверен с текущим деревом: `go build ./...` и `go vet ./...` проходят в режимах `binary` и `-tags service`. Тесты лежат в `/tests` (`loops`, `minheap`, `config`).

Приоритеты: **P0** — ломает работу или безопасность; **P1** — архитектурный долг; **P2** — качество кода. Все P0 из ревью закрыты. Ниже — что сделано и что ещё открыто.

В `/tests` уже есть проверки чистых функций (`make test`) и хореография воркера (`tests/workers`). Поведенческие проблемы (§2) закрыты, включая ядро «исполнители и события»; интеграционный сценарий «create → run → finished» с живой БД всё ещё нужен как страховка для этапов 5+ (репозиторий, интерфейсы). Учебный порядок поверх этого долга — [IDEAS.md](IDEAS.md).

---

## 1. Критические дефекты (P0) — закрыты

| # | Было | Как закрыто |
|---|---|---|
| 1.1 | `ON CONFLICT (name)` без уникального индекса | `CREATE UNIQUE INDEX idx_tasks_name` в `migrations/20260804172809_create_app_table.sql` |
| 1.2 | Пустой тег в `settings.xml` затирал `.env` | `internal/config`: пустой тег пропускается; непустой XML не перекрывает env и `.env` |
| 1.3 | Тестовые `INSERT` в schema-миграции | Данные в `migrations/seed/`, команда `scheduler seed` / `make seed`, отдельная таблица `goose_seed_version` |
| 1.4 | Сравнение токена через `!=` | `subtle.ConstantTimeCompare` в `middleware/auth.go` |
| 1.5 | `http.Server` без таймаутов и без лимита тела | `ReadHeaderTimeout` 10 с, `Read`/`Write` 30 с, `Idle` 60 с; `http.MaxBytesReader` на 1 МиБ в `request.Validate` |
| 1.6 | Маршрутные middleware затирали глобальные по индексу | `router.go` делает `append`; у `Route` есть `Public bool` (Auth не вешается) |

Приоритет настроек зафиксирован: окружение процесса > `.env` > непустой `settings.xml` > default. [DEPLOYMENT.md](DEPLOYMENT.md) §6 и §7 всё ещё описывают внешний `goose`, отсутствие индекса и seed внутри schema-миграции.

---

## 2. Поведенческие проблемы (P1) — закрыты

| # | Было | Как закрыто |
|---|---|---|
| 2.1 | Исполнители сами отправляли события жизненного цикла (`Before`/`Execute`/`After` + `data map`) | Интерфейс сужен до `Executor{ValidateConfig, Execute(ctx, task) (Result, error)}`; `Result{Output, Meta}`. Воркер единолично шлёт `task_started` → `Execute` → `task_finished`/`task_failed`/`task_interrupted` и логирует вывод. `Before`/`After`, `TaskExecution`, `Observer` и `Logger` у исполнителей убраны; дубль `HTTPHandler.fail`/`notifyFailed` исчез. Зависимость `handler → loops` снята, воркер зависит от `events.Sink` |
| 2.2 | Остановка процесса помечала выполняющиеся задачи `FAILED` | `APP_SHUTDOWN_GRACE` (default `30s`): задача работает с неотменённым контекстом, отмена — только после grace. Отмена по shutdown отличается от настоящей ошибки (`execCtx.Err()`), прерванные задачи уходят в `task_interrupted` → `ReleaseClaimToPending` (`PENDING`, `next_run_at = now`). `closeTimeout` в `App` теперь производная от `APP_SERVER_HTTP_TIMEOUT + APP_SHUTDOWN_GRACE + 5s` |
| 2.3 | Несогласованные `enabled`/`status` у завершённых одноразовых | Зафиксирован инвариант `enabled=false` ⇔ `status=DISABLED`; последний результат — в новом поле `last_status_id` (миграция `20261112100000_add_last_status.sql`, в DTO — `lastStatus`). Завершение — одна SQL-строка `CompleteTask`: `next_run_at = now + interval_sec` считается в SQL из колонки (заодно из событий убран `interval_sec`). Фильтр `status=SUCCESS/FAILED` мапится на `last_status_id` — старые клиенты не ломаются, `status=DISABLED` теперь находит выключенные одноразовые |
| 2.4 | `APP_API_MAX_LIMIT` не ограничивал запрос без `limit` | Default: `APP_API_MAX_LIMIT`, если задан, иначе `100`; явный `limit` сверх потолка → `400`, как раньше |
| 2.5 | Детали бизнес-валидации не доходили до клиента | `validateTask` собирает `[]apperr.FieldError`; исполнители возвращают `apperr.NewValidationError` с именами полей (`config.url`, `config.command`, …); неизвестный `type` — `FieldError{Name: "type"}`. Клиент получает `fields` в ответе `400` |
| 2.6 | `config` на вход — объект, на выход — строка | `TaskDTOResponse.Config json.RawMessage` — объект в ответе. Колонка в БД осталась `VARCHAR` (перевод в `JSONB` — открытый §7.2). Breaking change зафиксирован в changelog |
| 2.7 | `SyncLoop` логировал Info каждый проход | `no tasks ready for worker` и `found tasks to process` переведены на Debug |
| 2.8 | Задача с удалённым типом «залипала» | `handler not found` → событие `task_unsupported` → `MarkAsUnsupported` (`DISABLED` + `last_error`), повтор не планируется |

Хореография воркера покрыта `tests/workers` (success/failed/unsupported/interrupted + «ошибка до истечения grace — не interrupted»).

---

## 3. Архитектура (P1) — закрыты

### 3.1 Направление зависимостей — сделано

Граф после правок:

```
tasks/handler (executor) ──► domain
workers ──► events.Sink, tasks/handler
loops.Observer ──► obshandlers
obshandlers ──► TaskStateWriter          (интерфейс в obshandlers, не *TasksService)
loops.SyncLoop ──► DueTaskSource         (UnlockStale, GetTasksDueWithin)
loops.SchedulerLoop ──► TaskClaimer      (ClaimTask, ReleaseClaim)
tasks/transport/http ──► service-интерфейс + domain.ListFilter/ListResult
tasks/service ──► TasksRepository        (интерфейс в service) + domain
tasks/repository/pg реализует TasksRepository и не отдаёт типы фильтра наружу
```

Как закрыто:

- `events.Sink` уже был с §2.1: `Observer.Send` его реализует, воркер зависит от интерфейса, исполнители `loops` не импортируют.
- `ListFilter` и `ListResult` живут в `tasks/domain`. HTTP и сервис больше не импортируют `repository/pg` ради фильтра.
- `obshandlers.TaskStateWriter` покрывает `MarkAsStarted/Finished/Failed/Interrupted/Unsupported`, `GetTask`, `EnqueueAfterComplete`, `ReleaseInFlight`.
- `loops.DueTaskSource` — то, что читает `SyncLoop`. Конкретный `*TasksService` передаётся из `app`.

`loops` по-прежнему импортирует `obshandlers` (реестр обработчиков собирается в `app` и отдаётся `Observer`). Целевая нарезка пакетов из §10 (`lifecycle`, `executor`, `scheduler`) — отдельный перенос, к направлению зависимостей он ничего не добавляет.

### 3.2 Конструктор `NewApp` запускает горутины — сделано

`NewApp` собирает зависимости. `App.Run` запускает `Observer`, `SyncLoop`, `SchedulerLoop`, воркеры и HTTP-сервер. Ошибка сборки откатывается одним списком closers. `Close` до `Run` закрывает пул и логи и не ждёт циклы, которые не стартовали.

### 3.3 Чтение конфигурации размазано по четырём пакетам — сделано

`config.Load()` один раз собирает `Config{App, DB, Server, Logger}`. Длительности — `time.Duration`. Вариантов `NewConfigMust` нет. Приоритет: окружение процесса > `.env` > непустой `settings.xml` > default. Зафиксирован в `tests/config/load_test.go` и в [CONFIGURATION.md](CONFIGURATION.md) §1.

### 3.4 Три независимых механизма поиска файлов настроек — сделано

`config.ResolveAppDir()` — cwd, затем каталог бинарника, затем его родитель. `.env`, `settings.xml` и `LOGGER_PATH` считаются от этого каталога. `internal/dotenv` остался парсером `.env` и по-прежнему не перезаписывает уже заданные переменные.

### 3.5 События на `map[string]any` — сделано

`interval_sec` из событий убран ещё в §2.3: `next_run_at` считается в SQL. Поле `Event.Data map[string]any` снято. Воркер шлёт типизированные конструкторы, обработчики читают поля без type assertion:

```go
type TaskStarted     struct { WorkerID int }
type TaskFinished    struct { Output string }
type TaskFailed      struct { Err error }
type TaskUnsupported struct { Err error }
```

`TaskID` и `Status` остаются на конверте `events.Event` (`NewTaskStarted`, `NewTaskFinished`, `NewTaskFailed`, `NewTaskInterrupted`, `NewTaskUnsupported`). `task_interrupted` дополнительного payload не несёт.

### 3.6 Обновления через `map[string]any` с именами колонок — сделано

`repository.UpdateTask(ctx, id, map[string]any)` и `service.UpdateTask` удалены. У каждой операции своя SQL-строка в `repository/pg/update_task.go`:

| Метод | Кто вызывает |
|---|---|
| `MarkStarted(ctx, id, owner, now)` | `MarkAsStarted` |
| `CompleteTask` / `ReleaseClaimToPending` | `MarkAsFinished` / `MarkAsFailed` / `MarkAsInterrupted` (уже были явными) |
| `MarkUnsupported(ctx, id, msg, now)` | `MarkAsUnsupported` |
| `SetEnabled(ctx, id, enabled, now)` | `MarkAsEnabled` / `MarkAsDisabled` |
| `Reschedule(ctx, id, nextRunAt, now)` | `RunTaskNow` |
| `UpdateDefinition(ctx, id, domain.TaskUpdate)` | `UpdateTaskFields`; `NextRunAt == nil` не трогает колонку |

`UnlockTask` и `MarkPending` существовали только ради мёртвых `Unlock`/`MarkAsPending` из §5.1 и удалены вместе с ними.

### 3.7 `CreateTask` без контекста — сделано

`CreateTask(ctx, task)` на репозитории, сервисе и HTTP-интерфейсе. Ручка передаёт `r.Context()`. Таймаут операции — `context.WithTimeout(ctx, OpTimeout)`, не `context.Background()`.

### 3.8 `heap.Interface` торчит наружу — сделано

`heap.Interface` реализует неэкспортируемый `taskItems`. `TaskHeap` снаружи отдаёт `PushTask` / `Upsert` / `Remove` / `Get` / `Len`. `index map[int64]int` обновляется в `Swap`/`Push`/`Pop`, `Get` и `removeLocked` идут по нему. Порядок при равном `NextRunAt` и семантика in-flight не менялись (`tests/minheap`).

### 3.9 `SyncLoop` хранит `ctx` в структуре — сделано

`SyncLoop.Start(ctx)` получает контекст аргументом, поле `ctx` убрано. `SchedulerLoop.Start(ctx)` уже был таким.

---

## 4. Безопасность и надёжность (P1) — закрыты

| # | Было | Как закрыто |
|---|---|---|
| 4.1 | Пароль БД вставлялся в URL без экранирования; `sslmode=disable` захардкожен; размер пула не настраивался | `ConnString` собирается через `url.UserPassword` + `net.JoinHostPort` (уже было); `DB_SSLMODE` в конфиге с валидацией `pg_sslmode` (уже было); добавлен `DB_MAX_CONNS` — применяется к `pgxpool.Config.MaxConns` в `pool/pool.go`, `0` = умолчание pgx |
| 4.2 | IP-allowlist без CIDR и без нормализации (`::ffff:127.0.0.1`, `[::1]`) | `middleware/auth.go` переведён на `net/netip`: записи парсятся как `netip.Prefix` (CIDR) либо точный `netip.Addr`; адрес клиента нормализуется через `Unmap()`. Некорректные записи игнорируются с warning. Покрыто `tests/middleware` (CIDR, IPv4-mapped, `::1`) |
| 4.3 | Нет проверки `Content-Type`; тело принимало неизвестные поля (`interval_sec` вместо `intervalSec` молча игнорировалось) | `request.Validate` требует `Content-Type: application/json` (с параметрами тоже подходит) → `415` через новый `apperr.ErrUnsupportedMediaType`; `DisallowUnknownFields` на теле ручки → `400` с `json: unknown field "…"`. Покрыто `tests/request` |
| 4.4 | Ротация логов без удержания — диск заполнялся | `LOGGER_MAX_FILES` / `LOGGER_MAX_AGE_DAYS` в `LoggerConfig`; `rotatingFile.enforceRetention` при каждой ротации удаляет файлы своего потока (appName+kind) старше maxAge и лишние сверх maxFiles. `0` — без ограничения, как раньше |
| 4.5 | Вывод shell-задачи писался в лог без ограничения | `cappedBuffer` на stdout/stderr процесса: в память, лог и событие попадает максимум 64 КиБ, дальше — пометка `...(truncated)` (как `trimBody` у HTTP, но с ограничением на входе, без чтения всего вывода). CHECKLIST #9 |
| 4.6 | `shell`-задачи = удалённое выполнение команд для любого с токеном | Флаг `APP_ALLOW_SHELL_TASKS` (default `false`): без него исполнитель не регистрируется в `wire.go` — shell-задачу нельзя создать (неизвестный `type`), существующие при запуске получают `task_unsupported` → `DISABLED`. Задокументировано в [TASK_TYPES.md](TASK_TYPES.md) и changelog как breaking change. CHECKLIST #17 |
| 4.7 | Request-ID в контексте под строковым ключом | Уже закрыто ранее: `context.WithValue(ctx, ctxkey.RequestID, …)`, ключ типизированный (`ctxkey.contextKey`) |
| 4.8 | Логирование репозитория через `logger.FromContext` — no-op в контексте SyncLoop | Логирование убрано из `repository/pg/list_tasks.go` и `get_tasks_due_within.go`; ошибки и так возвращаются вызывающему |
| 4.9 | Ошибки `Before`/`Execute` в воркере — одно и то же `task_failed` с разным источником; `defer Body.Close()` шлёт событие | Закрыто в §2.1: события шлёт только воркер, ровно одно на исход |

---

## 5. Качество кода (P2) — закрыты

### 5.1 Мёртвый код — сделано

| Было | Как закрыто |
|---|---|
| `TaskHeap.PopTask`, `Contains`, `MarkInFlight` | удалены из `schedule/queue.go` |
| `TasksService.MarkAsPending`, `Unlock` | удалены; за ними сняты и методы репозитория `UnlockTask`/`MarkPending` из `repository/pg/update_task.go` |
| `statuses.IsValidStatus` | удалён вместе с тестом |
| закомментированные `domain.NewTask` и константы `EventTaskCreated`/`EventTaskNextRunAt`/… | удалены |
| `Server.APIConfig()` | удалён метод, неиспользуемое поле `apiConfig` и параметр `NewServer` |
| `middleware.GetMiddlewares` | удалён |
| `Bundle.Sync` | удалён, `Close` синкает файлы напрямую |
| `Config.Timezone` / `APP_TIMEZONE` | удалены из конфига, `.env`/`settings.xml`/примеров и документации |
| `domain.NewTaskUninitialized` писал `intervalSec` в `NextRunAt` | поле не заполняется — `next_run_at` считает сервис |
| колонка `anchor_at` | удалена миграцией `20261202120000_drop_anchor_at.sql`; `INSERT` в `CreateTask` и seed-миграция очищены |

### 5.2 Именование — сделано

| Было | Стало |
|---|---|
| `package appackaging` в каталоге `apppackaging` | `package apppackaging` |
| `tasks/transport/http` → `package http` | `package taskshttp` — больше не затеняет `net/http` |
| `internal/tasks/handler` | `internal/tasks/executor`: `HTTPExecutor`, `ShellExecutor`, `Registry`, `NewRegistry`, `GetExecutor` |
| `internal/obshandlers` | `internal/lifecycle` |
| `internal/loops` содержит `Observer` | `events.Bus` (`internal/events/bus.go`); `events` не импортирует `lifecycle` — реестр уходит за интерфейс `events.HandlerRegistry`, цикла нет |
| `internal/workers/common.go` | `worker.go` |
| `minheap.TaskHeap` | `internal/schedule`, `TaskQueue` (пакет назван по роли) |
| `apperr.ErrConflict = "error conflict"` | `"conflict"` |
| `TasksService.MarkAs*` vs `Unlock`/`UnlockStale` | единый глагол: `Mark*`; мёртвый `Unlock` удалён, `UnlockStale` оставлен — это разблокировка claims, а не переход состояния |

### 5.3 Дублирование — сделано

- `TaskFinishedHandler`/`TaskFailedHandler` — общий `BaseHandler.completeTask(ctx, event, mark)`: mark → reload → enqueue.
- `closeTimeout`: единая точка `app.GracefulStopTimeout(cfg)` = `APP_SERVER_HTTP_TIMEOUT + APP_SHUTDOWN_GRACE + 5s`; используется и в `wire.go`, и в service-режиме (`Stop` службы, fallback 65 s при недоступном конфиге).
- Дубль `HTTPHandler.fail`/`Worker.notifyFailed`/inline в `ShellHandler.Execute` снят ранее в §2.1 — события шлёт только воркер.
- `hasHeader` осознанно оставлен: замена на `http.Header` изменила бы JSON-контракт `config.headers` (`map[string]string` → `map[string][]string`).
- `scripts/linux` + `scripts/win` остаются зеркалом; переход на `mage`/`task`/Go-скрипт — отдельное решение в §9.

### 5.4 Типы — сделано

- `domain.Task.StatusID`/`LastStatusID`, `TaskUpdate.StatusID`, `ListFilter.StatusID`/`LastStatusID` — `statuses.StatusID` (pgx сканирует и кодирует именованный int через underlying type).
- `TaskDTOResponse.ID` — `int64`, как остальные числа; ответ `DELETE` тоже отдаёт числовой `id`. Breaking change зафиксирован в changelog и [API.md](API.md).
- `new(*task)` и `new(string(raw))` — осознанная привязка к Go 1.26 (`go.mod` требует `go 1.26.2`), не трогаем.

### 5.5 Мелочи — сделано

- `SchedulerLoop.processNextTask`: пустая куча ждёт только `Changed()` и `ctx.Done()` — секундный таймер убран.
- `SchedulerLoop.dispatch`: экспоненциальный backoff при ошибке claim (1 с → 30 с, сброс после первого успешного обращения к БД) вместо фиксированной секунды.
- `events.Bus.Send` без `recover`: отправка держит `RLock` на весь `send`, канал закрывается только в `Stop` под полной блокировкой — гонки «проверил `closed` → канал закрыт» не существует.
- `ListTasks` — один запрос с `COUNT(*) OVER ()` вместо пары `COUNT(*)` + `SELECT`; `total` всегда консистентен с данными. Общий список полей сканирования — `taskScanDests`.
- `GetTasksDueWithin` принимает `time.Duration` на всей цепочке: репозиторий → сервис → `loops.DueTaskSource` (вызывающий больше не конвертирует `Duration` → `int`).
- `format.go`: `inline`-формат пишет LF на Unix и CRLF только на Windows.

---

## 6. API (P1/P2)

| # | Предложение | Зачем |
|---|---|---|
| 6.1 | `GET /health` (без Auth, `Route.Public`) и `GET /ready` (пинг БД) | мониторинг, k8s/systemd-проверки. Блокер §1.6 снят. CHECKLIST #8 |
| 6.2 | `POST /tasks` с существующим `name` → `409` или `200` только при идентичном теле | сейчас повторный `POST` с **другим** телом молча возвращает старую задачу — клиент считает, что создал новую |
| 6.3 | `DELETE` → `204 No Content` | REST-соглашение; `{"id": "12"}` в ответе не несёт информации |
| 6.4 | `PATCH` вместо `PUT` для частичного обновления | семантика; `PUT` подразумевает полную замену |
| 6.5 | Фильтр `name` (точный/префикс) в `GET /tasks`, `GET /tasks/by-name/{name}` | единственный естественный ключ для клиентов — имя |
| 6.6 | `POST /tasks/{id}/run` → ответ `202` с задачей **после** постановки — уже так; добавить `Location`/ссылку на `GET` | удобство опроса |
| 6.7 | Хранить историю запусков (`task_runs`: started_at, finished_at, status, exit_code, output_head) | сейчас виден только последний результат; CHECKLIST #13 |
| 6.8 | OpenAPI-спецификация (`docs/openapi.yaml`), генерация из кода или вручную | клиентам и для контрактных тестов |
| 6.9 | Валидация `type` на уровне `request` (`oneof=shell http` динамически из реестра) | ошибка попадёт в `fields` |
| 6.10 | Единая обработка `fields=`: `SelectFields` делает `Marshal → Unmarshal → фильтр → Marshal` | работает, но 3 прохода JSON на каждый элемент; можно отдавать `map` напрямую из DTO |

---

## 7. База данных (P1)

| # | Предложение | Статус |
|---|---|---|
| 7.1 | `CREATE UNIQUE INDEX idx_tasks_name ON tasks (name)` | сделано в начальной миграции |
| 7.2 | `config VARCHAR` → `JSONB` (+ `CHECK (jsonb_typeof(config) = 'object')`) | открыто: валидность JSON гарантирует БД, появляются запросы по содержимому |
| 7.3 | `CHECK (interval_sec >= 0)`, `CHECK ((locked_by IS NULL) = (locked_at IS NULL))` | открыто: инварианты сейчас только в коде |
| 7.4 | `anchor_at` — удалить или использовать (§5.1) | сделано: колонка удалена миграцией `20261202120000_drop_anchor_at.sql` |
| 7.5 | `BIGINT` unix-секунды → `TIMESTAMPTZ` | открыто: если менять — вместе с API (`RFC3339` вместо чисел) |
| 7.6 | Встроить миграции (`embed` + goose как библиотека): `scheduler migrate up` | сделано: `migrations/embed.go`, `internal/migrate`, `make migrate` вызывает бинарник |
| 7.7 | Seed отдельно от DDL | сделано: `migrations/seed/`, `scheduler seed` |

---

## 8. Тесты

Первый уровень частично закрыт в `tests/` (`make test`): heap, `ShouldAdopt`, загрузка конфига, статусы, auth, `fields`, валидация `shell`/`http`, пути, inline-лог. Интеграция с Postgres всё ещё впереди — это страховка для репозитория, не блокер уже закрытых этапов 4–5. Ниже исходный набор; первый уровень — чистые функции, без БД:

| Что | Где | Почему первым |
|---|---|---|
| `ShouldAdopt` | `loops/sync.go` | уже выделена в чистую функцию с комментариями-инвариантами — просится в table-test |
| `TaskHeap`: Upsert/Pop/InFlight/Changed, порядок при равных `NextRunAt` | `minheap` | ядро планирования |
| `Auth` middleware: пустой ключ, неверный ключ, IP не в списке, OK | `middleware/auth.go` | безопасность; `httptest` |
| `SelectFields`, `ParseFields` | `response/fields.go` | публичное поведение API |
| `parsePagination`, парсинг фильтров | `tasks/transport/http/list_tasks.go` | много веток |
| `validateHTTPConfig`, `HTTPConfig.payload/method/timeout/accepts`, `parseShellConfig` | `handler/e_http.go`, `e_shell.go` | контракт `config` |
| `config.Load`: приоритет env / `.env` / непустой XML, пустой тег не затирает | `tests/config` | сделано |
| `pathutil.Resolve` | `utils/pathutil` | кроссплатформенные ветки |
| `formatEntry`, `sanitize`, `maxSizeBytes` | `logger` | формат логов — контракт для внешних парсеров |

Второй уровень — интеграционные с PostgreSQL (`testcontainers-go` или `DATABASE_URL` из окружения, `t.Skip` без него): репозиторий целиком, сценарий «create → claim → finished → next_run_at сдвинулся», stale unlock.

Третий — HTTP end-to-end через `httptest.Server` с реальным сервисом и моком репозитория (интерфейсы из §3.1 это позволяют).

---

## 9. Инструменты и процесс

- `golangci-lint` с `errcheck`, `staticcheck`, `govet`, `gocritic`, `revive`; `.golangci.yml` в репозиторий. Поймает неиспользуемый код, `ctx` в структуре.
- `Makefile`: цели `test`, `lint`, `fmt`. `make migrate` и `make seed` уже гоняют встроенный goose. `make run` по-прежнему делает `go mod tidy` при каждом запуске (`scripts/linux/run.sh`) — убрать (меняет `go.sum` под ногами).
- CI уже в [`.github/workflows/ci.yml`](../.github/workflows/ci.yml): `go test -race`, `go vet` обоих тегов, сборка linux/windows. Релиз по тегу `v*` — [`.github/workflows/release.yml`](../.github/workflows/release.yml). `golangci-lint` не подключён: открытые пункты этого файла его уронят.
- `Dockerfile` (пример — в `DEPLOYMENT.md` §6) и сервис `scheduler` в `compose.yaml` рядом с Postgres. Встроенные миграции уже позволяют гонять `scheduler migrate up` внутри контейнера — абзац `DEPLOYMENT.md` §6 про внешний goose устарел.
- `changelog.txt` → `CHANGELOG.md` в формате Keep a Changelog; версия в бинарник через `-ldflags "-X main.version=…"` и `scheduler --version`.
- Один короткий `README.md` со ссылками на `docs/` — каркас уже такой. Поправить отставшие куски `CONFIGURATION.md` и `DEPLOYMENT.md` (см. §1).

---

## 10. Целевая структура пакетов

```
cmd/schedulerapp/main.go              (команды: run [default], migrate, seed, version)
internal/
  config/        Load() → Config{App, DB, Server, Logger}; поиск каталога; приоритеты
  logger/        без изменений по сути; + retention
  storage/pg/    пул + репозиторий tasks (один пакет, явные методы)
  domain/        Task, Status, ListFilter, TaskUpdate, ошибки домена
  executor/      Executor interface, shell, http, registry        (бывш. tasks/handler)
  scheduler/     TaskQueue (heap), SyncLoop, SchedulerLoop, Worker (бывш. minheap, loops, workers)
  lifecycle/     Bus (бывш. Observer) + типизированные события + обработчики (бывш. events, obshandlers)
  service/       TasksService (бизнес-операции над domain + storage + queue)
  api/           http.Server, router, middleware, request/response, tasks handlers, health
  app/           сборка (без запуска горутин), Run/Close
  launcher/      binary / windows service (бывш. apppackaging)
migrations/      только DDL; seed отдельно                          (уже так)
```

Правила зависимостей: `api → service → domain, storage(интерфейс)`; `scheduler → service(интерфейсы), domain`; `executor → domain`; `lifecycle → service(интерфейсы)`; никто, кроме `app`, не знает конкретных типов соседей.

`TaskClaimer`, `DueTaskSource` и `TaskStateWriter` уже отвязали циклы и обработчики событий от `*service.TasksService` (§3.1). Дальше — только перенос пакетов, не смена направления.

Переименования §5.2 выполнены: `minheap` → `schedule` (`TaskQueue`), `tasks/handler` → `tasks/executor`, `obshandlers` → `lifecycle`, Observer → `events.Bus`. Отступление от схемы выше: `Bus` живёт в `events`, а не в `lifecycle` — так реестр уходит за интерфейс `events.HandlerRegistry`, и цикла импортов нет. Остались слияние `schedule`+`loops`+`workers` в `scheduler`, объединение `events`+`lifecycle`, пакеты `api/` и `launcher/` — чистый перенос.

---

## 11. Порядок работ

Каждый этап — отдельный PR, после которого всё собирается и работает. Оценка — в рабочих днях для одного человека. Этап 1 из исходного плана выполнен.

| Этап | Содержание | Пункты | Риск | Оценка |
|---|---|---|---|---|
| **0. Страховка** | Тесты на чистые функции (§8) — часть уже в `tests/`, см. [IDEAS.md](IDEAS.md); хореография воркера — `tests/workers`. Дальше `golangci-lint` и CI. Интеграционный сценарий с базой всё ещё открыт | §8, §9 | нет | 1–2 д |
| **2. Чистка** | Мёртвый код (§5.1) удалён; переименования пакетов (§5.2) выполнены механически | §5.1, §5.2 | — | **сделано** |
| **3. Конфигурация** | Пакет `config`, одна загрузка, типизированные duration, `ResolveAppDir`, приоритет env > `.env` > xml | §3.3, §3.4 | — | сделано |
| **4. Исполнители и события** | Узкий `Executor`; воркер владеет жизненным циклом; `next_run_at` считается в SQL; finished/failed-обработчики объединены через `enqueueAfterComplete`; типизированные события вместо `map[string]any` | §2.1, §4.9, §3.5, §5.3 | — | **сделано** (плюс тесты `tests/workers`) |
| **5. Репозиторий и сервис** | Явные методы вместо `map[string]any`; `ctx` в `CreateTask`; `ListFilter` в домен; интерфейсы для `SyncLoop`/`lifecycle`; куча без наружного `heap.Interface` | §3.6, §3.7, §3.1, §3.8 | — | **сделано** |
| **6. App lifecycle** | `NewApp` без горутин и `Run/Close` уже есть; grace-период остановки и прерванные задачи → `PENDING` сделаны в §2.2 | §2.2 | — | **сделано** |
| **7. API** | `/health`, `/ready`; `DELETE → 204`; OpenAPI. `config` как объект, детали валидации в `fields`, `APP_API_MAX_LIMIT` как default — сделаны в §2.4–2.6, breaking changes объявлены в changelog | §6, §2.4–2.6 (закрыты) | средний | 1–2 д |
| **8. Надёжность** | Retention логов, лимит вывода shell, CIDR в allowlist, `DB_SSLMODE`/`DB_MAX_CONNS`, `DisallowUnknownFields` и `Content-Type` на теле API, флаг `APP_ALLOW_SHELL_TASKS` закрыты в §4; backoff в планировщике — в §5.5 | §4, §5.5 | — | **сделано** |
| **9. БД и инструменты** | `JSONB`, `CHECK`-ограничения, Dockerfile, единый build-скрипт, правка `DEPLOYMENT.md`. `anchor_at` удалён в §5.1 | §7.2–7.5, §9 | средний: миграция данных | 1–2 д |

Итого ~4–8 дней после закрытых §2 и §3. Этапы 2, 4, 5, 6 и 8 закрыты. `/health` (§6.1) больше не ждёт правки роутера и может войти в этап 7 отдельно.

---

## 12. Что трогать не стоит

- **Алгоритм планирования** (heap + in-flight + claim в БД + `ShouldAdopt`) — логически корректен, хорошо прокомментирован, покрывает гонки между SyncLoop и завершением задачи. Структура кучи из §3.8 уже скрыта; семантику планирования не менять.
- **Порядок graceful stop** — правильный (источники → очередь → воркеры → события → БД); grace-период для задач добавлен в §2.2.
- **Envelope ответов, `apperr` → HTTP-коды, `fields=`** — рабочая основа, расширять, не переписывать.
- **Формат логов `inline`** — если его уже читают внешние системы, менять только с версионированием.
- **Два потока логов (api/runtime)** — удобное разделение, оставить.
- **Встроенные миграции и отдельный seed** — схема уже та, что предлагалась в §7.6–7.7. Не возвращать внешний `goose` и не смешивать seed обратно в DDL.
