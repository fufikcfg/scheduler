# Архитектура и принцип работы

Документ описывает, как устроен `scheduler` внутри: какие компоненты есть, как задача проходит путь от строки в PostgreSQL до выполнения и обратно, как устроены блокировки, очередь и остановка.

Связанные документы: [CONFIGURATION.md](CONFIGURATION.md), [DEPLOYMENT.md](DEPLOYMENT.md), [API.md](API.md), [TASK_TYPES.md](TASK_TYPES.md).

---

## 1. Назначение

`scheduler` — однопроцессный планировщик периодических задач.

- Источник истины — таблица `tasks` в PostgreSQL.
- Каждая задача имеет `type` (`shell`, `http`), JSON-`config`, `interval_sec` и `next_run_at` (unix-секунды).
- Задача выполняется, когда наступает `next_run_at`; после выполнения `next_run_at` сдвигается на `interval_sec` вперёд.
- `interval_sec = 0` — одноразовая задача: выполняется один раз и выключается.
- Управление — через REST API (`/api/v1/tasks…`) или напрямую через SQL.

Приложение рассчитано на **один экземпляр** на одну базу (см. [CHECKLIST.md](CHECKLIST.md), раздел «Не делаем»). Блокировки в БД защищают от повторного запуска внутри процесса и от «зависших» задач после аварийного завершения, но не от второго экземпляра.

---

## 2. Структура репозитория

```
cmd/schedulerapp/main.go        точка входа
internal/
  app/                          сборка зависимостей (wire.go), запуск/остановка (app.go, run.go)
  config/                       одна загрузка настроек и каталог приложения
  apppackaging/                 выбор режима сборки: обычный бинарник или Windows-служба (build tag `service`)
  dotenv/                       разбор .env (не перезаписывает уже заданные переменные)
  logger/                       zap-логгер, два файла (api/runtime), ротация, свой формат
  repository/pg/pool/           пул соединений pgx
  transport/http/
    server/                     http.Server, chi-роутер, префикс /api
    middleware/                 request-id, логирование, recover, аутентификация
    request/, response/         декодирование/валидация тела, единый envelope ответа, фильтр fields=
  schedule/                     in-memory приоритетная очередь задач по next_run_at (TaskQueue) + in-flight карта
  loops/                        SyncLoop (сверка с БД), SchedulerLoop (выбор и claim)
  workers/                      пул воркеров, исполняющих задачи из канала jobs
  events/, lifecycle/           типизированные события и Bus (раздача по каналу), обработчики (запись статусов в БД)
  statuses/                     перечисление статусов задач
  tasks/
    domain/                     доменная модель Task
    executor/                   исполнители типов задач: shell, http; реестр по type
    repository/pg/              SQL-операции над tasks
    service/                    бизнес-логика: create/update/claim/mark/run-now
    transport/http/             HTTP-ручки /tasks
    module.go                   сборка repo → service → http для модуля tasks
  migrations/                   goose-миграции (embed: схема, seed, seed/adhoc)
scripts/linux, scripts/win      сборка, запуск, генерация ключа, служба Windows
settings/                       примеры .env и settings.xml
```

---

## 3. Компоненты

```mermaid
flowchart LR
  subgraph PG[PostgreSQL]
    T[(tasks)]
  end

  subgraph APP[scheduler process]
    API[HTTP API<br/>/api/v1/tasks]
    SVC[TasksService]
    REPO[TasksRepository]
    HEAP[(TaskQueue<br/>min-heap by next_run_at<br/>+ inFlight)]
    SYNC[SyncLoop<br/>каждые APP_SYNC_LOOP]
    SCHED[SchedulerLoop]
    JOBS[[jobs chan<br/>APP_JOB_BUFFER]]
    W[Workers ×APP_WORKER_LIMIT]
    H{{Executors<br/>shell / http}}
    OBS[Bus<br/>events chan 1000]
    EH[Event handlers<br/>started / finished / failed]
  end

  API --> SVC --> REPO --> T
  SVC <--> HEAP
  SYNC --> SVC
  SYNC --> HEAP
  SCHED --> HEAP
  SCHED -->|ClaimTask| SVC
  SCHED --> JOBS --> W --> H
  H -->|events| OBS --> EH --> SVC
```

### 3.1 TaskQueue (`internal/schedule`)

In-memory min-heap задач, отсортированный по `NextRunAt`, затем по `ID`. Дополнительно хранит карту `inFlight: taskID → unix-время`, в которой находятся задачи, уже снятые с кучи и переданные на выполнение.

Ключевые операции:

| Метод | Что делает |
|---|---|
| `Upsert(task)` | Удаляет старую запись с тем же ID и кладёт новую копию. Сигналит в `Changed()`. |
| `Peek()` | Копия ближайшей задачи без извлечения. |
| `PopDueAndMarkInFlight(now)` | Если вершина кучи просрочена (`NextRunAt <= now`) — извлекает её и помечает in-flight. |
| `Remove(id)`, `ClearInFlight(id)` | Снятие с планирования / снятие пометки «выполняется». |
| `IsInFlight(id)`, `ExpireInFlight(before)` | Проверка и массовое снятие устаревших пометок. |
| `Changed()` | Канал ёмкости 1; будит SchedulerLoop при любом изменении кучи. |

Все методы потокобезопасны (RWMutex). Куча хранит **копии** задач, поэтому изменения доменного объекта снаружи на неё не влияют.

### 3.2 SyncLoop (`internal/loops/sync.go`)

Периодическая сверка кучи с базой. Запускается сразу при старте, затем каждые `APP_SYNC_LOOP`.

Один проход (`CheckoutStorage`):

1. **Снятие зависших блокировок.** Если `APP_LOCK_TIMEOUT > 0`: `UPDATE tasks SET locked_by=NULL, locked_at=NULL, status_id=PENDING WHERE status_id=RUNNING AND locked_at <= now - APP_LOCK_TIMEOUT`. Это защита от падения процесса в середине выполнения: после перезапуска такая задача снова станет доступна через `APP_LOCK_TIMEOUT`. Также чистится in-flight карта по тому же порогу.
2. **Выборка задач, которые нужно выполнить в ближайшее окно.** `GetTasksDueWithin(APP_SYNC_LOOP)` возвращает задачи, у которых:
   - `enabled = TRUE`,
   - нет блокировки (`locked_by IS NULL AND locked_at IS NULL`),
   - `status_id IN (PENDING, SUCCESS, FAILED)`,
   - `next_run_at <= now + APP_SYNC_LOOP`,
   - `interval_sec > 0 OR status_id = PENDING` (одноразовая задача после FAILED не перезапускается сама).
3. **Решение, обновлять ли кучу** — функция `ShouldAdopt(inFlight, scheduled, stored)`:
   - задача in-flight — не трогаем (в БД у неё ещё старый `next_run_at`);
   - задачи нет в куче — добавляем;
   - в куче более свежая запись (`scheduled.UpdatedAt > stored.UpdatedAt`) — не откатываем;
   - одинаковый `UpdatedAt`, но в БД `next_run_at` не позже — не трогаем;
   - иначе — `Upsert`.

Следствия: задача, добавленная **через API**, попадает в кучу сразу (сервис делает `heap.Upsert`), а задача, вставленная **напрямую в SQL**, будет подхвачена не позже чем через `APP_SYNC_LOOP`, и только если её `next_run_at` попадает в окно `now + APP_SYNC_LOOP`. Задача с далёким `next_run_at` попадёт в кучу на одном из следующих проходов.

### 3.3 SchedulerLoop (`internal/loops/scheduler.go`)

Единственная горутина, которая решает, *когда* отправить задачу на выполнение.

Цикл:

1. `Peek()` вершину кучи. Если куча пуста — ждать `Changed()` или 1 секунду.
2. Если `NextRunAt` в будущем — таймер до этого момента; прерывается по `Changed()` (кто-то изменил кучу — пересчитать) или по `ctx.Done()`.
3. `PopDueAndMarkInFlight(now)` — снять задачу с кучи, пометить in-flight.
4. **Claim в БД**: `UPDATE tasks SET locked_by='scheduler', locked_at=now, status_id=RUNNING WHERE id=? AND enabled AND locked_by IS NULL AND status_id IN (PENDING,SUCCESS,FAILED)`.
   - Ошибка БД → вернуть задачу в кучу, снять in-flight, пауза 1 с.
   - 0 строк (кто-то выключил/удалил/залочил) → снять in-flight, задачу отбросить.
   - Успех → перечитать строку из БД и отправить `*Task` в канал `jobs`.
5. Если при отправке в `jobs` сработал `ctx.Done()` — снять claim (`ReleaseClaim`), вернуть задачу в кучу.

Пока задача in-flight, `SyncLoop` её игнорирует, а `POST /tasks/{id}/run` вернёт 409.

### 3.4 Workers (`internal/workers`)

`APP_WORKER_LIMIT` горутин читают из `jobs`. Для каждой задачи:

```
handler := registry.GetHandler(task.Type)      // нет → событие Failed
data := {"worker_id": N}
handler.Before(ctxNoCancel, task, data)         // парсинг config, событие Started; ошибка → Failed
result, err := handler.Execute(ctx, task, data) // собственно работа; ошибка/nil → Failed
handler.After(ctxNoCancel, task, result, data)  // логирование вывода; при OK → событие Finished
```

`Before`/`After` получают контекст без отмены (`context.WithoutCancel`), чтобы завершающие шаги прошли даже при остановке приложения. `Execute` получает отменяемый контекст: при остановке процесса выполняющиеся команды прерываются (shell-процесс убивается, HTTP-запрос отменяется), и задача помечается FAILED с ошибкой вида `signal: killed` / `context canceled`.

Подробно о типах задач — [TASK_TYPES.md](TASK_TYPES.md).

### 3.5 Event bus и обработчики событий (`internal/events`, `internal/lifecycle`)

Воркеры и исполнители не пишут в БД напрямую — они отправляют события в `events.Bus` (буферизованный канал на 1000 событий). Одна горутина читает события **последовательно**, поэтому `Started` → `Finished` для одной задачи всегда обрабатываются по порядку.

| Событие | Что происходит в БД | Что происходит с кучей |
|---|---|---|
| `task_started` | `status=RUNNING, locked_by='worker-N', locked_at=now` | — |
| `task_finished` | `status=SUCCESS, last_run_at=now, last_error=NULL`, снять lock; `interval_sec>0` → `next_run_at = now+interval`; иначе `enabled=false` | снять in-flight; если задача включена и периодическая → `Upsert`, иначе `Remove` |
| `task_failed` | `status=FAILED, last_run_at=now, last_error=<текст>`, снять lock; `interval_sec>0` → `next_run_at = now+interval` | аналогично `finished` |

Отправка события в остановленный Bus не блокирует и не паникует: событие отбрасывается с предупреждением в лог.

### 3.6 TasksService и репозиторий (`internal/tasks/service`, `internal/tasks/repository/pg`)

Сервис — единственная точка, которая одновременно меняет БД и кучу, поэтому все пути (API, SyncLoop, события) проходят через него.

Основные операции:

- `CreateTask` — валидация (имя, тип, `interval_sec >= 0`, валидация `config` соответствующим исполнителем), `INSERT … ON CONFLICT (name) DO NOTHING`; при конфликте возвращается уже существующая задача. Новая включённая задача сразу кладётся в кучу.
- `UpdateTaskFields` — частичное обновление, валидация объединённой задачи, пересчёт `next_run_at` при смене интервала, смена статуса при смене `enabled`, обновление кучи.
- `MarkEnabled/MarkDisabled` — переключение `enabled` и статуса, удаление из кучи при выключении.
- `RunTaskNow` — `next_run_at = now`, `status = PENDING`, `Upsert` в кучу. Отказ, если задача in-flight (409) или выключена (400).
- `ClaimTask/ReleaseClaim`, `MarkStarted/Finished/Failed`, `UnlockStale` — обслуживают планировщик и события.
- `DeleteTask` — `DELETE` + удаление из кучи и in-flight.

Все SQL-операции выполняются с таймаутом `DB_TIMEOUT`.

### 3.7 HTTP-слой (`internal/transport/http`, `internal/tasks/transport/http`)

- chi-роутер, все маршруты под `/api/<version>/…`, сейчас только `v1`.
- Цепочка middleware для каждого маршрута: `RequestID` → `Logger` (пишет в api-лог) → `Recoverer` → `Auth`.
- `Auth`: заголовок `X-PRIVATE-TOKEN` должен совпасть с `APP_KEY`, затем IP клиента (из `RemoteAddr`, без `X-Forwarded-For`) должен быть в `APP_ALLOW_IP`. Пустой `APP_KEY` → всем 401, пустой allowlist → всем 403.
- Единый envelope ответов и маппинг ошибок (`apperr`) на HTTP-коды — см. [API.md](API.md).

---

## 4. Модель данных

Таблица `tasks` (миграция `internal/migrations/20260804172809_create_app_table.sql`):

| Колонка | Тип | Назначение |
|---|---|---|
| `id` | BIGSERIAL PK | идентификатор |
| `name` | VARCHAR NOT NULL | имя; логически уникально (используется `ON CONFLICT (name)`) |
| `enabled` | BOOLEAN | участвует ли в планировании |
| `type` | VARCHAR | `shell` / `http` — ключ в реестре исполнителей |
| `config` | JSONB NULL | JSON-объект конфигурации исполнителя (`chk_tasks_config_object`) |
| `status_id` | INTEGER FK → `task_statuses` | текущий статус |
| `last_status_id` | INTEGER FK → `task_statuses` NULL | исход последнего запуска (SUCCESS/FAILED), пока задача снова в PENDING/DISABLED |
| `interval_sec` | BIGINT | период; `0` — одноразовая (`chk_tasks_interval_sec_nonneg`) |
| `next_run_at` | BIGINT | unix-секунды следующего запуска |
| `last_run_at` | BIGINT NULL | unix-секунды последнего завершения |
| `last_error` | VARCHAR NULL | текст последней ошибки (сбрасывается при успехе) |
| `updated_at`, `created_at` | BIGINT | unix-секунды |
| `locked_by` | TEXT NULL | `scheduler` (после claim) → `worker-N` (после старта) |
| `locked_at` | BIGINT NULL | когда поставлена блокировка; по ней работает `APP_LOCK_TIMEOUT` |

Индексы: `(enabled, status_id, next_run_at)` для выборки готовых задач, `(locked_by, locked_at)` для снятия зависших блокировок.
`locked_by`/`locked_at` заданы или сняты только парой (`chk_tasks_lock_pair`).

История запусков — таблица `task_runs` (та же миграция): `task_id` (FK → `tasks`, `ON DELETE CASCADE`), `started_at`, `finished_at`, `status` (`SUCCESS`/`FAILED`/`INTERRUPTED`), `error_message`, `output_head`; индекс `(task_id, id DESC)`. Поля записи — см. [API.md](API.md).

Справочник `task_statuses`:

| id | name | Смысл |
|---|---|---|
| 1 | `PENDING` | ждёт запуска |
| 2 | `RUNNING` | выполняется (есть lock) |
| 3 | `SUCCESS` | последнее выполнение успешно |
| 4 | `FAILED` | последнее выполнение с ошибкой (см. `last_error`) |
| 5 | `DISABLED` | выключена через API/`enabled=false` при создании |

Все временные поля — unix-время в секундах (UTC); часовой пояс на расчёты не влияет.

---

## 5. Жизненный цикл задачи

```mermaid
stateDiagram-v2
  [*] --> PENDING: POST /tasks (enabled=true)
  [*] --> DISABLED: POST /tasks (enabled=false)
  PENDING --> RUNNING: claim + start
  SUCCESS --> RUNNING: claim + start
  FAILED --> RUNNING: claim + start
  RUNNING --> SUCCESS: finished
  RUNNING --> FAILED: failed
  RUNNING --> PENDING: stale lock > APP_LOCK_TIMEOUT
  PENDING --> DISABLED: /disable, PUT enabled=false
  SUCCESS --> DISABLED: /disable
  FAILED --> DISABLED: /disable
  DISABLED --> PENDING: /enable, PUT enabled=true
  SUCCESS --> [*]: interval_sec=0 → enabled=false
```

Полная последовательность для периодической задачи:

```mermaid
sequenceDiagram
  participant DB as PostgreSQL
  participant S as SyncLoop
  participant H as TaskQueue
  participant L as SchedulerLoop
  participant W as Worker
  participant X as Executor
  participant O as Bus

  S->>DB: UnlockStale, GetTasksDueWithin
  S->>H: Upsert(task)
  L->>H: Peek → ждать next_run_at
  L->>H: PopDueAndMarkInFlight
  L->>DB: ClaimTask (locked_by=scheduler, RUNNING)
  L->>W: jobs <- task
  W->>X: Before → event Started
  X-->>O: task_started
  O->>DB: locked_by=worker-N
  W->>X: Execute
  W->>X: After → event Finished / Failed
  X-->>O: task_finished
  O->>DB: SUCCESS, next_run_at=now+interval, unlock
  O->>H: ClearInFlight, Upsert(task)
```

Особые случаи:

- **Одноразовая (`intervalSec=0`)**: при создании `next_run_at = now`, выполняется сразу. После успеха — `enabled=false`, `status=SUCCESS`, из кучи удаляется. После ошибки — `status=FAILED`, `enabled` остаётся `true`, но повторно не планируется (условие `interval_sec > 0 OR status = PENDING`). Перезапуск — `POST /tasks/{id}/run`.
- **`/run` сейчас**: `next_run_at = now`, статус `PENDING`, задача кладётся в кучу → выполнится в ближайшие миллисекунды. Если задача уже выполняется — 409.
- **`/disable` во время выполнения**: текущий запуск не прерывается. По завершении обработчик события выставит `SUCCESS`/`FAILED`, `enabled` останется `false`, в кучу задача не вернётся.
- **`/enable` с просроченным `next_run_at`**: `next_run_at` не меняется, задача кладётся в кучу и выполняется сразу.
- **Падение процесса во время выполнения**: строка остаётся `RUNNING` с `locked_by=worker-N`. После перезапуска `SyncLoop` снимет блокировку, когда `locked_at` станет старше `APP_LOCK_TIMEOUT`, и задача вернётся в `PENDING`.
- **Остановка процесса во время выполнения**: `Execute` прерывается отменой контекста, задача помечается `FAILED` (`last_error` вида `exit error: signal: killed`), `next_run_at` сдвигается на интервал.

---

## 6. Запуск и остановка процесса

### Старт

`NewApp` (`internal/app/wire.go`) только собирает зависимости и при ошибке закрывает уже открытые лог и пул. Фоновые циклы он не запускает.

1. `config.Load`: каталог приложения, `.env`, окружение, `settings.xml` (см. [CONFIGURATION.md](CONFIGURATION.md)).
2. Логгер: два файла (`…_api.log`, `…_runtime.log`) + stdout.
3. Пул pgx и `Ping` базы — при недоступности БД приложение не стартует.
4. Создание кучи, канала `jobs`, реестра исполнителей, модуля `tasks` (repo → service → http-ручки).
5. Регистрация обработчиков событий и исполнителей `shell`/`http`.
6. HTTP-сервер и маршруты.

`App.Run` запускает `Bus.Listen`, `SyncLoop.Start`, `SchedulerLoop.Start`, воркеры и блокируется на `http.Server.ListenAndServe` до остановки.

### Остановка (`internal/app/app.go`, `run.go`)

Триггер — `SIGINT`/`SIGTERM` (интерактивный режим) или `Stop` от менеджера служб Windows. Второй `Ctrl+C` — немедленный выход с кодом 1.

Порядок (общий лимит 35 с):

1. Отмена корневого контекста → `http.Server.Shutdown` с таймаутом `APP_SERVER_HTTP_TIMEOUT`.
2. Дождаться `SchedulerLoop` и `SyncLoop` (больше ничего не попадёт в `jobs`).
3. `Worker.Stop`: закрыть `jobs`, дождаться воркеров (текущие `Execute` прерываются отменой контекста).
4. `Bus.Stop`: закрыть канал событий и обработать всё, что в нём осталось (статусы в БД будут записаны).
5. Закрыть пул БД и файлы логов.

---

## 7. Режимы сборки

| Режим | Как собирается | Поведение |
|---|---|---|
| `binary` | `go build ./cmd/schedulerapp` | Интерактивный запуск, сигналы ОС. Аргументы `install/uninstall/start/stop/restart` обрабатываются `kardianos/service` (регистрация службы), но сам процесс службой не управляется. |
| `service` | `go build -tags service ./cmd/schedulerapp` | Если запущен менеджером служб Windows — работает как служба (`Start`/`Stop`). Из консоли ведёт себя как `binary`. |

Выбор режима в скриптах сборки — переменная `APP_BIN` в `.env`. Само приложение `APP_BIN` не использует.

Рабочий каталог (`config.ResolveAppDir`): первый из `cwd`, каталога бинарника, его родителя, в котором найден `.env`, `settings.xml` или `settings/settings.xml`. Относительно него разрешаются `LOGGER_PATH` и рабочий каталог службы.

---

## 8. Логи

- Два потока: **api** (HTTP-запросы и ошибки ручек) и **runtime** (циклы, воркеры, события, вывод задач). Оба дублируются в stdout.
- Имя файла: `YYYY-MM-DD_HH-MM-SS_<APP_NAME>_<pid>_api.log` / `…_runtime.log` в `LOGGER_PATH`.
- Ротация: при смене календарного дня или при превышении `LOGGER_MAX_SIZE_MB`. Старые файлы не удаляются.
- Форматы: `inline` (одна строка `[yyyy/MM/dd hh:mm:ss][Level]: message = … | key = value`, CRLF) и `console` (стандартный zap с caller).
- Уровни: `Debug`, `Info`, `Warning`, `Error`, `Critical`.

Что искать в runtime-логе:

| Сообщение | Смысл |
|---|---|
| `found tasks to process` / `no tasks ready for worker` | проход SyncLoop |
| `added task to heap` | задача принята в кучу |
| `executing task` | задача отправлена воркеру |
| `task was not claimed` | claim не прошёл (задача выключена/удалена/залочена) |
| `shell task output` / `http task finished` | вывод задачи |
| `task executed successfully` / `task execution failed` | итог |
| `unlocked stale tasks` | сняты зависшие блокировки |
| `observer stopped, dropping event` | событие пришло после остановки |
