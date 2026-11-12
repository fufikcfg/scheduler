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

## 3. Архитектура (P1)

### 3.1 Направление зависимостей: исполнители зависят от циклов

Текущий граф (упрощённо):

```
tasks/handler ──► loops (Observer) ──► obshandlers ──► tasks/service ──► tasks/repository/pg
workers ──► loops, tasks/handler
loops.SyncLoop ──► *service.TasksService
loops.SchedulerLoop ──► TaskClaimer          (уже интерфейс: ClaimTask, ReleaseClaim)
tasks/transport/http ──► tasks/repository/pg (ListFilter, ListResult)
tasks/service ──► repository.ListFilter      (тип фильтра объявлен в пакете pg)
```

С момента ревью сдвинулся только планировщик: `SchedulerLoop` зависит от `TaskClaimer`, а не от `*TasksService`. Остальное на месте.

Проблемы:

- `tasks/handler` (shell/http) импортирует `loops` только ради типа `*loops.Observer`. Исполнитель — самый низкоуровневый компонент, а зависит от самого высокоуровневого.
- `loops` импортирует `obshandlers`, `obshandlers` импортирует `tasks/service` конкретным типом. `SyncLoop` тоже держит `*service.TasksService`.
- HTTP-транспорт и сервис импортируют пакет репозитория ради `ListFilter`/`ListResult`.

**Что сделать:**

- Ввести интерфейс `events.Sink { Send(events.Event) }` в пакете `events`; `Observer` его реализует; исполнители/воркер зависят от интерфейса (после §2.1 исполнителям он вообще не нужен).
- `ListFilter`/`ListResult` перенести в `tasks/domain` (или `tasks/service`); репозиторий их принимает/возвращает.
- `obshandlers` принимает узкий интерфейс (`TaskStateWriter` с `MarkAsStarted/Finished/Failed`, `GetTask`, `EnqueueAfterComplete`), а не `*service.TasksService`. Аналогично `loops.SyncLoop`.

Целевое направление: `transport → service → (domain, repository-интерфейс)`; `loops/workers → service-интерфейсы`; `handler → domain` и больше ничего.

### 3.2 Конструктор `NewApp` запускает горутины — сделано

`NewApp` собирает зависимости. `App.Run` запускает `Observer`, `SyncLoop`, `SchedulerLoop`, воркеры и HTTP-сервер. Ошибка сборки откатывается одним списком closers. `Close` до `Run` закрывает пул и логи и не ждёт циклы, которые не стартовали.

### 3.3 Чтение конфигурации размазано по четырём пакетам — сделано

`config.Load()` один раз собирает `Config{App, DB, Server, Logger}`. Длительности — `time.Duration`. Вариантов `NewConfigMust` нет. Приоритет: окружение процесса > `.env` > непустой `settings.xml` > default. Зафиксирован в `tests/config/load_test.go` и в [CONFIGURATION.md](CONFIGURATION.md) §1.

### 3.4 Три независимых механизма поиска файлов настроек — сделано

`config.ResolveAppDir()` — cwd, затем каталог бинарника, затем его родитель. `.env`, `settings.xml` и `LOGGER_PATH` считаются от этого каталога. `internal/dotenv` остался парсером `.env` и по-прежнему не перезаписывает уже заданные переменные.

### 3.5 События на `map[string]any` — частично закрыто

- **Сделано:** `interval_sec` из событий убран — `next_run_at` считается в SQL (`CompleteTask`: `next_run_at = $now + interval_sec`); расхождения при смене интервала во время выполнения больше нет. События шлёт только воркер, поэтому choreography-расхождений нет.
- **Осталось:** `events.Event.Data map[string]any` ещё на месте (`worker_id`, `error` читаются через type assertion). Типизированные события:
  ```go
  type TaskStarted  struct { TaskID int64; WorkerID int }
  type TaskFinished struct { TaskID int64; Output string }
  type TaskFailed   struct { TaskID int64; Err error }
  ```

### 3.6 Обновления через `map[string]any` с именами колонок

- **Где:** `repository.UpdateTask(ctx, id, map[string]any)`, вызовы из `service/mark_task.go`, `update_task.go`, `run_task.go` с ключами `"status_id"`, `"locked_by"`…
- **Почему важно:** stringly-typed; порядок обхода map случайный → каждая комбинация даёт другой текст SQL (pgx кеширует prepared statements по тексту); сервис знает имена колонок — утечка слоя хранения.
- **Что сделать:** явные методы репозитория под каждую бизнес-операцию: `MarkStarted(ctx, id, owner, now)`, `MarkFinished(ctx, id, now)`, `MarkFailed(ctx, id, msg, now)`, `SetEnabled(ctx, id, enabled, now)`, `Reschedule(ctx, id, nextRunAt, now)`, `UpdateDefinition(ctx, id, TaskUpdate)`. Каждый — одна фиксированная SQL-строка.

### 3.7 `CreateTask` без контекста

- **Где:** `repository.CreateTask(task)` открывает `context.WithTimeout(context.Background(), …)`; `service.CreateTask(task)` без `ctx`; HTTP-ручка не передаёт `r.Context()`.
- **Что сделать:** `CreateTask(ctx, task)` сквозь все слои — единообразно с остальными методами.

### 3.8 `heap.Interface` торчит наружу

- **Где:** `minheap.TaskHeap` экспортирует `Len/Less/Swap/Push/Pop` — любой вызов `Push` в обход `PushTask` ломает инварианты (без мьютекса, без удаления дубликата).
- **Что сделать:** внутренний тип `taskItems []*domain.Task` реализует `heap.Interface`, `TaskHeap` его оборачивает. Заодно `Get`/`removeLocked` — O(n) линейный поиск; хранить `index map[int64]int` и обновлять в `Swap` → O(log n). При сотнях задач не критично, при тысячах — заметно.

### 3.9 `SyncLoop` хранит `ctx` в структуре — сделано

`SyncLoop.Start(ctx)` получает контекст аргументом, поле `ctx` убрано. `SchedulerLoop.Start(ctx)` уже был таким.

---

## 4. Безопасность и надёжность (P1)

| # | Проблема | Где | Что сделать |
|---|---|---|---|
| 4.1 | Пароль БД вставляется в URL без экранирования; `sslmode=disable` захардкожен. `pgxpool.ParseConfig` вызывается уже на этой строке | `pool/config.go` `ConnString`, `pool/pool.go` | Собирать через поля `ConnConfig` (`Host`/`User`/`Password`…) или `url.UserPassword`. `DB_SSLMODE` в конфиг. Добавить `DB_MAX_CONNS`. |
| 4.2 | IP-allowlist без CIDR и без нормализации (`::ffff:127.0.0.1`, `[::1]`) | `middleware/auth.go` | `net/netip`: `netip.ParsePrefix`, `addr.Unmap()`; принимать `10.0.0.0/8`. |
| 4.3 | Нет проверки `Content-Type`; тело API-запроса принимает неизвестные поля. Лимит 1 МиБ уже есть (`MaxBytesReader`). `DisallowUnknownFields` включён только для `config` исполнителя | `request/decode.go` | `DisallowUnknownFields` на теле ручки (опечатка `interval_sec` вместо `intervalSec` сейчас молча игнорируется), требование `application/json`. |
| 4.4 | Ротация логов без удержания — диск заполняется | `logger/rotate.go` | `LOGGER_MAX_FILES`/`LOGGER_MAX_AGE_DAYS`, удаление старых при ротации. Либо `lumberjack`. |
| 4.5 | Вывод shell-задачи пишется в лог без ограничения | `handler/e_shell.go` | Лимит (например 64 КиБ) с пометкой `…(truncated)`, как уже сделано для HTTP (`trimBody`). CHECKLIST #9. |
| 4.6 | `shell`-задачи = удалённое выполнение команд для любого с токеном | `handler/e_shell.go` | Минимум — задокументировано в `TASK_TYPES.md`; лучше флаг `APP_ALLOW_SHELL_TASKS` и/или allowlist исполняемых файлов. CHECKLIST #17. |
| 4.7 | Request-ID в контексте под строковым ключом | `middleware/common.go`: `context.WithValue(ctx, RequestIDHeader, …)` | Типизированный ключ в `ctxkey` (staticcheck SA1029). Логгер уже кладётся через `ctxkey.Logger`. |
| 4.8 | Логирование репозитория через `logger.FromContext` | `repository/pg/list_tasks.go`, `get_tasks_due_within.go` | В контексте SyncLoop логгера нет — вызов no-op. Убрать логирование из репозитория; ошибки и так возвращаются. |
| 4.9 | Ошибки `Before`/`Execute` в воркере — одно и то же `task_failed` с разным источником; `defer Body.Close()` шлёт событие | `workers`, `e_http.go` | **Сделано** в §2.1: события шлёт только воркер, ровно одно на исход. |

---

## 5. Качество кода (P2)

### 5.1 Мёртвый код (ни одного вызова)

| Символ | Файл |
|---|---|
| `TaskHeap.PopTask`, `Contains`, `MarkInFlight` | `minheap/task.go` |
| `TasksService.MarkAsPending`, `Unlock`, `UpdateTask` | `service/mark_task.go`, `update_task.go` |
| `statuses.IsValidStatus` | `statuses/common.go` |
| `domain.NewTask` (параметры `config`/`payload` перепутаны: в `Type` попадает `config`) | `domain/task.go` |
| `Server.APIConfig()` | `server/server.go` — метод никто не вызывает; поле `apiConfig` при этом используется |
| `middleware.GetMiddlewares` | `middleware/common.go` — сборка идёт через `BaseMiddlewares` + `AuthMiddleware` |
| `Bundle.Sync` | `logger/logger.go` — `Close` синкает файлы напрямую |
| `EventTaskCreated`, `EventTaskNextRunAt`, `EventTaskLastRunAt`, `EventTaskLockedAt`, `EventTaskLockedBy` | `events/task.go` |
| `Config.Timezone` / `APP_TIMEZONE` | `app/config.go` (читается, нигде не применяется) |
| колонка `anchor_at` | записывается в `CreateTask`, не читается нигде |
| `domain.NewTaskUninitialized` ставит `NextRunAt: intervalSec` | бессмысленное значение, перезаписывается сервисом |

Удалить. `anchor_at` — миграцией `DROP COLUMN`, либо начать использовать (якорь для «расписание от фиксированной точки», чтобы интервалы не «плыли» на время выполнения — сейчас `next_run_at = finish + interval`, а не `start + interval`).

С ревью снято: поле `Server.middlewares` убрано; каталогов `storage/` и `out/` в дереве нет; `APP_SERVER_PORT` — рабочий fallback в `Config.ListenAddr` и описан в [CONFIGURATION.md](CONFIGURATION.md).

### 5.2 Именование

| Сейчас | Проблема | Предложение |
|---|---|---|
| `package appackaging` в каталоге `apppackaging` | имя пакета ≠ каталогу | `package apppackaging` или переименовать каталог в `launcher` |
| `internal/tasks/transport/http` → `package http` | затеняет `net/http`, который сам же импортирует | `package taskshttp` или `tasksapi` |
| `internal/tasks/handler` | «handler» в Go-проектах обычно HTTP; здесь — исполнители задач | `internal/tasks/executor` |
| `internal/obshandlers` | непрозрачно | `internal/tasks/lifecycle` или `internal/events/handlers` |
| `internal/loops` содержит `Observer` | Observer — не loop | в `internal/events` (`events.Bus`) |
| `internal/workers/common.go` | файл `common.go` с единственным типом `Worker` | `worker.go` |
| `minheap.TaskHeap` | пакет назван по структуре данных, а не по роли | `internal/schedule` / `queue.TaskQueue` |
| `apperr.ErrConflict = "error conflict"` | текст попадает в `description` ответа | `"conflict"` |
| `TasksService.MarkAs*` vs `Unlock`/`UnlockStale` | смесь стилей | единый глагол |

Заголовок `X-PRIVATE-TOKEN` в `README.md` и `docs/API.md` совпадает с кодом.

### 5.3 Дублирование

- `TaskFinishedHandler.Handle` и `TaskFailedHandler.Handle` — идентичны на 80 % (mark → get → enqueue). После §3.5 сводятся к одному `completeTask(ctx, id, outcome)`.
- `HTTPHandler.fail` ≡ `Worker.notifyFailed` ≡ inline-блок в `ShellHandler.Execute`.
- `closeTimeout = 35s` в `app/run.go` и `35 * time.Second` в `apppackaging/service/service.go` — одна константа, лучше производная от `APP_SERVER_HTTP_TIMEOUT + grace`.
- Откат ресурсов при ошибке сборки — один список closers в `wire.go` (§3.2).
- `hasHeader` в `e_http.go` — есть `http.Header.Get` с канонизацией, если держать `headers` как `http.Header`.
- `scripts/linux/*.sh` и `scripts/win/*.bat` — зеркальная логика сборки на двух языках. Вариант: `mage`/`task`/Go-скрипт `go run ./tools/build`, одинаковый на всех ОС.

### 5.4 Типы

- `domain.Task.StatusID int64` при наличии `statuses.StatusID` — хранить сразу `statuses.StatusID` (pgx скан в именованный int-тип работает).
- `TaskDTOResponse.ID string`, остальные числа — `int64`. Либо всё числами, либо везде строки; текущая асимметрия без объяснения.
- `new(*task)` и `new(string(raw))` — синтаксис Go 1.26 (`new` от выражения). `go.mod` требует `go 1.26.2`, привязка осознанная.

### 5.5 Мелочи

- `SchedulerLoop.processNextTask`: при пустой куче `time.After(time.Second)` в цикле — аллокация таймера каждую секунду; достаточно ждать `Changed()` и `ctx.Done()` без таймаута.
- `SchedulerLoop.dispatch`: при ошибке БД — `time.After(time.Second)` блокирует весь планировщик; лучше экспоненциальный backoff и не блокировать другие задачи.
- `Observer.Send` — `recover()` на отправку в закрытый канал рядом с флагом `closed`. С флагом под мьютексом и `select` на `done` можно обойтись без паники: гонка «проверил `closed` → `Stop` закрыл канал → отправка» всё ещё закрывается `recover`.
- `ListTasks` делает два запроса (`COUNT(*)` + `SELECT`) без транзакции — `total` может не совпасть с данными при конкурентной записи. Для админ-API приемлемо; альтернатива — `COUNT(*) OVER()`.
- `GetTasksDueWithin(seconds int)` — принимает `int`, вызывающий конвертирует `Duration` → `int(Seconds())`; принимать `time.Duration`.
- `format.go`: формат `inline` пишет CRLF и в файл на Linux — для `grep`/`tail` неудобно; `\n` на Unix, `\r\n` только на Windows (или только для stdout).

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
| 7.4 | `anchor_at` — удалить или использовать (§5.1) | открыто |
| 7.5 | `BIGINT` unix-секунды → `TIMESTAMPTZ` | открыто: если менять — вместе с API (`RFC3339` вместо чисел) |
| 7.6 | Встроить миграции (`embed` + goose как библиотека): `scheduler migrate up` | сделано: `migrations/embed.go`, `internal/migrate`, `make migrate` вызывает бинарник |
| 7.7 | Seed отдельно от DDL | сделано: `migrations/seed/`, `scheduler seed` |

---

## 8. Тесты

Первый уровень частично закрыт в `tests/` (`make test`): heap, `ShouldAdopt`, загрузка конфига, статусы, auth, `fields`, валидация `shell`/`http`, пути, inline-лог. Интеграция с Postgres всё ещё впереди — без неё этап 4 лучше не начинать. Ниже исходный набор; первый уровень — чистые функции, без БД:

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

Третий — HTTP end-to-end через `httptest.Server` с реальным сервисом и моком репозитория (после §3.1 интерфейсы это позволят).

---

## 9. Инструменты и процесс

- `golangci-lint` с `errcheck`, `staticcheck`, `govet`, `gocritic`, `revive`; `.golangci.yml` в репозиторий. Поймает §4.7, неиспользуемый код, `ctx` в структуре.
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

`TaskClaimer` у `SchedulerLoop` — уже шаг в эту сторону. Остальные циклы и обработчики событий всё ещё знают `*service.TasksService`.

---

## 11. Порядок работ

Каждый этап — отдельный PR, после которого всё собирается и работает. Оценка — в рабочих днях для одного человека. Этап 1 из исходного плана выполнен.

| Этап | Содержание | Пункты | Риск | Оценка |
|---|---|---|---|---|
| **0. Страховка** | Тесты на чистые функции (§8) — часть уже в `tests/`, см. [IDEAS.md](IDEAS.md); хореография воркера — `tests/workers`. Дальше `golangci-lint` и CI. Интеграционный сценарий с базой всё ещё нужен до этапа 5 | §8, §9 | нет | 1–2 д |
| **2. Чистка** | Удалить мёртвый код (§5.1); переименования пакетов (§5.2) — чисто механически | §5.1, §5.2 | низкий, большой diff | 0.5–1 д |
| **3. Конфигурация** | Пакет `config`, одна загрузка, типизированные duration, `ResolveAppDir`, приоритет env > `.env` > xml | §3.3, §3.4 | — | сделано |
| **4. Исполнители и события** | Узкий `Executor`; воркер владеет жизненным циклом; `next_run_at` считается в SQL; finished/failed-обработчики объединены через `enqueueAfterComplete` | §2.1, §4.9, часть §3.5, §5.3 | — | **сделано** (плюс тесты `tests/workers`); открытый остаток — типизированные события вместо `map[string]any` |
| **5. Репозиторий и сервис** | Явные методы вместо `map[string]any` (`CompleteTask` и `ReleaseClaimToPending` уже такие); `ctx` в `CreateTask`; `ListFilter` в домен; интерфейсы для `SyncLoop`/`obshandlers`. Инвариант `enabled`/`status` закрыт в §2.3 | §3.6, §3.7, §3.1 | средний | 1–2 д |
| **6. App lifecycle** | `NewApp` без горутин и `Run/Close` уже есть; grace-период остановки и прерванные задачи → `PENDING` сделаны в §2.2 | §2.2 | — | **сделано** |
| **7. API** | `/health`, `/ready`; `DELETE → 204`; OpenAPI. `config` как объект, детали валидации в `fields`, `APP_API_MAX_LIMIT` как default — сделаны в §2.4–2.6, breaking changes объявлены в changelog | §6, §2.4–2.6 (закрыты) | средний | 1–2 д |
| **8. Надёжность** | Retention логов, лимит вывода shell, CIDR в allowlist, `DB_SSLMODE`, backoff в планировщике, `DisallowUnknownFields` на теле API | §4.1–4.5, §4.3, §5.5 | низкий | 1–2 д |
| **9. БД и инструменты** | `JSONB`, `CHECK`-ограничения, `anchor_at`, Dockerfile, единый build-скрипт, правка `DEPLOYMENT.md` | §7.2–7.5, §9 | средний: миграция данных | 1–2 д |

Итого ~6–10 дней после закрытых §3.2–3.4 и §2. Этап 2 можно делать в любой момент; этапы 4 и 6 закрыты; 5 опирается на 4. `/health` (§6.1) больше не ждёт правки роутера и может войти в этап 7 отдельно.

---

## 12. Что трогать не стоит

- **Алгоритм планирования** (heap + in-flight + claim в БД + `ShouldAdopt`) — логически корректен, хорошо прокомментирован, покрывает гонки между SyncLoop и завершением задачи. Менять только структуру (§3.8), не семантику.
- **Порядок graceful stop** — правильный (источники → очередь → воркеры → события → БД); grace-период для задач добавлен в §2.2.
- **Envelope ответов, `apperr` → HTTP-коды, `fields=`** — рабочая основа, расширять, не переписывать.
- **Формат логов `inline`** — если его уже читают внешние системы, менять только с версионированием.
- **Два потока логов (api/runtime)** — удобное разделение, оставить.
- **Встроенные миграции и отдельный seed** — схема уже та, что предлагалась в §7.6–7.7. Не возвращать внешний `goose` и не смешивать seed обратно в DDL.
