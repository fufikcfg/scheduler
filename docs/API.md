# REST API

Базовый URL: `http://<APP_SERVER_URL>/api/v1`. Все ответы — `Content-Type: application/json`.

Машиночитаемая спецификация — [openapi.yaml](openapi.yaml) (OpenAPI 3).

Содержание: [Аутентификация](#1-аутентификация) · [Формат ответа](#2-формат-ответа) · [Объект Task](#3-объект-task) · [Ручки](#4-ручки) · [Сценарии](#5-типовые-сценарии) · [Коды ошибок](#6-сводка-кодов-ошибок)

---

## 1. Аутентификация

Каждый запрос к `/api/*` проходит две проверки по порядку:

1. Заголовок `X-PRIVATE-TOKEN` должен точно совпасть с `APP_KEY`. Иначе — `401`.
2. IP клиента (из TCP-соединения, прокси-заголовки не учитываются) должен быть в `APP_ALLOW_IP`. Иначе — `403`.

Исключение — ручки мониторинга `GET /api/v1/health` и `GET /api/v1/ready`: они публичные (без токена и проверки IP), см. [4.9](#49-get-health--get-ready--мониторинг).

```bash
export APP_KEY=…                 # значение из .env
export API=http://127.0.0.1:8080/api/v1
alias sch='curl -sS -H "X-PRIVATE-TOKEN: $APP_KEY" -H "Content-Type: application/json"'
```

Ответы при отказе:

```json
{ "status": "error", "data": { "message": "invalid private token", "code": 401, "description": "unauthorized", "fields": [] } }
{ "status": "error", "data": { "message": "private token is not configured", "code": 401, "description": "unauthorized", "fields": [] } }
{ "status": "error", "data": { "message": "ip is not allowed", "code": 403, "description": "forbidden", "fields": [] } }
{ "status": "error", "data": { "message": "ip allowlist is empty", "code": 403, "description": "forbidden", "fields": [] } }
```

Дополнительно: заголовок `X-Request-ID` — если передан, возвращается как есть; иначе генерируется UUID и возвращается в ответе. Он же пишется в api-лог.

---

## 2. Формат ответа

Успех:

```json
{ "status": "success", "data": <объект | список> }
```

Список (только `GET /tasks`):

```json
{
  "status": "success",
  "data": {
    "items": [ … ],
    "meta": { "limit": 50, "offset": 0, "total": 120 }
  }
}
```

Ошибка:

```json
{
  "status": "error",
  "data": {
    "message": "failed validate create task",
    "code": 400,
    "description": "invalid argument",
    "fields": [ { "name": "name", "message": "name must be at least 3 characters" } ]
  }
}
```

- `message` — что делала ручка в момент ошибки (`failed create task`, `failed get task`, …).
- `description` — категория: `invalid argument`, `not found`, `conflict`, `unauthorized`, `forbidden`, `internal server error`.
- `fields` — список полей с ошибками; заполнен и для ошибок формата запроса (тело, query), и для бизнес-валидации: например невалидный `config` даёт `{ "name": "config.command", "message": "shell config.command is required" }`.

Ручки мониторинга `/health` и `/ready` envelope **не используют**: отвечают минимальным `{"status":"ok"}` — их парсят оркестраторы и балансировщики.

---

## 3. Объект Task

```json
{
  "id": 12,
  "name": "echo-job",
  "enabled": true,
  "type": "shell",
  "config": { "command": "echo", "args": ["hi"] },
  "status": "PENDING",
  "lastStatus": null,
  "intervalSec": 30,
  "nextRunAt": 1791748800,
  "lastRunAt": null,
  "lastError": null,
  "lockedBy": null,
  "lockedAt": null,
  "updatedAt": 1791748770,
  "createdAt": 1791748770
}
```

| Поле | Тип | Описание |
|---|---|---|
| `id` | string | Идентификатор (число в строке). |
| `name` | string | Уникальное имя, 3–255 символов. |
| `enabled` | bool | Участвует ли в планировании. |
| `type` | string | `shell` или `http`. |
| `config` | object \| null | JSON-конфиг исполнителя **объектом** — та же структура, что передавалась при создании. |
| `status` | string | Текущее состояние: `PENDING`, `RUNNING`, `DISABLED`. Инвариант: `enabled=false` ⇔ `status=DISABLED`. |
| `lastStatus` | string \| null | Результат последнего выполнения: `SUCCESS` или `FAILED`; `null`, если задача ещё не завершала запуск. |
| `intervalSec` | int | Период в секундах; `0` — одноразовая. |
| `nextRunAt` | int | Unix-секунды следующего запуска. |
| `lastRunAt` | int \| null | Unix-секунды последнего завершения. |
| `lastError` | string \| null | Текст последней ошибки; `null` после успешного запуска. |
| `lockedBy` | string \| null | `scheduler` или `worker-N`, пока задача выполняется. |
| `lockedAt` | int \| null | Когда взята блокировка. |
| `updatedAt`, `createdAt` | int | Unix-секунды. |

`config` симметричен: **на вход** и **на выход** — JSON-объект.

Завершённая одноразовая задача (`intervalSec = 0`) после запуска получает `enabled=false`, `status=DISABLED` и `lastStatus=SUCCESS`/`FAILED`. Повторная (`intervalSec > 0`) остаётся `PENDING` со сдвинутым `nextRunAt`, результат виден в `lastStatus`.

### Параметр `fields`

`GET /tasks`, `GET /tasks/{id}` и `GET /tasks/{id}/runs` принимают `?fields=a,b,c` — список полей объекта через запятую (имена как в JSON, camelCase). Неизвестное имя или пустой элемент → `400`:

```json
{ "status": "error", "data": { "message": "failed validate list tasks", "code": 400, "description": "invalid argument",
  "fields": [ { "name": "fields", "message": "unknown field: foo" } ] } }
```

---

## 4. Ручки

| Метод | Путь | Успех | Назначение |
|---|---|---|---|
| `POST` | `/tasks` | `201` / `200` | Создать задачу (идемпотентно по `name`) |
| `GET` | `/tasks` | `200` | Список с фильтрами и пагинацией |
| `GET` | `/tasks/{id}` | `200` | Одна задача |
| `PATCH` | `/tasks/{id}` | `200` | Частичное обновление |
| `DELETE` | `/tasks/{id}` | `204` | Удалить |
| `POST` | `/tasks/{id}/enable` | `200` | Включить |
| `POST` | `/tasks/{id}/disable` | `200` | Выключить |
| `POST` | `/tasks/{id}/run` | `202` | Запустить сейчас |
| `GET` | `/tasks/{id}/runs` | `200` | История запусков |
| `GET` | `/health` | `200` | Liveness, публичная |
| `GET` | `/ready` | `200` / `503` | Readiness (пинг БД), публичная |

`{id}` — положительное целое; иначе `400` с `fields: [{ "name": "id", "message": "invalid task id" }]`.

### 4.1 `POST /tasks` — создать

Тело:

| Поле | Тип | Обяз. | Правила |
|---|---|---|---|
| `name` | string | да | 3–255 символов, уникально |
| `type` | string | да | должен быть зарегистрирован: `shell`, `http` |
| `config` | object | да* | валидируется исполнителем выбранного типа (см. [TASK_TYPES.md](TASK_TYPES.md)); неизвестные ключи запрещены |
| `intervalSec` | int | нет | `>= 0`; по умолчанию `0` (одноразовая) |
| `enabled` | bool | нет | по умолчанию `true`; `false` → статус `DISABLED`, в планирование не попадает |

\* формально поле необязательно, но оба текущих исполнителя требуют непустой `config`.

Поведение:

- Новая задача: `201`, статус `PENDING` (или `DISABLED`), `nextRunAt = now + intervalSec`. Включённая задача сразу попадает в очередь планировщика — ждать `APP_SYNC_LOOP` не нужно.
- Задача с таким `name` уже существует и тело запроса **идентично** существующей (`name`, `type`, `config`, `intervalSec`, `enabled`; `config` сравнивается как JSON — порядок ключей и пробелы значения не имеют): `200` и существующая задача, вторая запись не создаётся.
- Задача с таким `name` существует, но тело **отличается**: `409 Conflict` (`description: "conflict"`) — молча вернуть чужую задачу нельзя, клиент считал бы, что создал новую. Изменить задачу — через `PATCH /tasks/{id}`.
- И на `201`, и на `200` ответ несёт заголовок `Location: /api/v1/tasks/{id}` — ссылку на созданную/существующую задачу.
- Неизвестный `type` отклоняется на уровне запроса (до бизнес-логики): `400` с `fields: [{ "name": "type", "message": "unknown task type \"foo\"" }]`. Список допустимых типов — зарегистрированные исполнители (см. `APP_EXECUTORS_ALLOWED`).

```bash
sch -X POST $API/tasks -d '{
  "name": "echo-job",
  "type": "shell",
  "intervalSec": 30,
  "config": { "command": "echo", "args": ["hello"] }
}'
```

```http
HTTP/1.1 201 Created
Location: /api/v1/tasks/12
X-Request-ID: 6f2b0c7e-…

{ "status": "success", "data": { "id": 12, "name": "echo-job", "enabled": true, "type": "shell",
  "config": { "command": "echo", "args": ["hello"] }, "status": "PENDING", "lastStatus": null, "intervalSec": 30,
  "nextRunAt": 1791748800, "lastRunAt": null, "lastError": null, "lockedBy": null, "lockedAt": null,
  "updatedAt": 1791748770, "createdAt": 1791748770 } }
```

Одноразовая HTTP-задача, выключенная при создании:

```bash
sch -X POST $API/tasks -d '{
  "name": "notify-once",
  "type": "http",
  "intervalSec": 0,
  "enabled": false,
  "config": { "url": "https://example.org/hook", "method": "POST", "body": { "event": "deploy" } }
}'
```

Ошибки:

| Код | Когда | Пример `message` / `fields` |
|---|---|---|
| `400` | невалидный JSON | `fields: [{ "name": "body", "message": "invalid JSON body: …" }]` |
| `400` | неизвестное поле в теле (`interval_sec` вместо `intervalSec`) | `fields: [{ "name": "body", "message": "invalid JSON body: json: unknown field \"interval_sec\"" }]` |
| `415` | нет `Content-Type` или он не `application/json` | `description: "unsupported media type"` |
| `400` | нарушены правила полей | `fields: [{ "name": "name", "message": "name must be at least 3 characters" }, { "name": "type", "message": "type is required" }]` |
| `400` | неизвестный `type` или невалидный `config` | `fields: [{ "name": "type", "message": "unknown task type \"foo\"" }]` или `[{ "name": "config.command", "message": "shell config.command is required" }]` |
| `409` | `name` занят и тело отличается от существующей задачи | `description: "conflict"` |

### 4.2 `GET /tasks` — список

Query-параметры:

| Параметр | Тип | Описание |
|---|---|---|
| `enabled` | bool | `true`/`false`/`1`/`0` |
| `type` | string | точное совпадение |
| `status` | string | одно из имён статуса, регистр не важен. `PENDING`/`RUNNING`/`DISABLED` фильтруют по текущему состоянию, `SUCCESS`/`FAILED` — по `lastStatus` (результату последнего запуска) |
| `limit` | int ≥ 1 | размер страницы; не передан → default `APP_API_MAX_LIMIT`, а если тот не задан — `100`. Явный `limit` больше `APP_API_MAX_LIMIT` → `400` |
| `offset` | int ≥ 0 | смещение; по умолчанию `0` |
| `fields` | CSV | какие поля вернуть |

Сортировка: `nextRunAt ASC, id ASC`. `meta.total` — число записей, подходящих под фильтры, без учёта пагинации.

```bash
sch "$API/tasks?enabled=true&status=failed&limit=20&offset=0&fields=id,name,lastStatus,lastError"
```

```json
{
  "status": "success",
  "data": {
    "items": [
      { "id": 7, "name": "test-failing-cmd", "lastStatus": "FAILED", "lastError": "exit error: exit status 1" }
    ],
    "meta": { "limit": 20, "offset": 0, "total": 1 }
  }
}
```

Ошибки `400` с `fields`: `enabled must be a boolean`, `unknown status filter`, `limit must be an integer`, `limit must be greater than or equal to 1`, `limit must be less than or equal to N`, `offset must be an integer`, `offset must be greater than or equal to 0`.

### 4.3 `GET /tasks/{id}` — одна задача

```bash
sch $API/tasks/12
sch "$API/tasks/12?fields=status,nextRunAt,lockedBy"
```

```json
{ "status": "success", "data": { "status": "RUNNING", "nextRunAt": 1791748800, "lockedBy": "worker-2" } }
```

`404`: `{ "message": "failed get task", "code": 404, "description": "not found" }`.

### 4.4 `PATCH /tasks/{id}` — частичное обновление

Семантика частичная: передаются только изменяемые поля, остальные остаются как есть — поэтому метод `PATCH`. `PUT` **не поддерживается** (чистая замена, алиаса нет): `PUT` получит `405 Method Not Allowed` от роутера. После слияния задача валидируется целиком (включая `config` под текущий `type`).

| Поле | Правила | Побочный эффект |
|---|---|---|
| `name` | 3–255, уникально | занято другой задачей → `409` |
| `type` | непустой, зарегистрирован | текущий `config` должен подходить новому типу |
| `config` | object | заменяется целиком |
| `intervalSec` | `>= 0` | `nextRunAt = now + intervalSec` (следующий запуск отсчитывается заново) |
| `enabled` | bool | `true` → статус `PENDING`, задача в очередь; `false` → `DISABLED`, из очереди убирается |

```bash
sch -X PATCH $API/tasks/12 -d '{ "intervalSec": 300, "config": { "command": "echo", "args": ["every 5 min"] } }'
```

Ответ `200` с полным объектом задачи.

Ошибки: `400` (валидация, в т.ч. `fields: [{ "name": "type", "message": "type is required" }]` при `"type": ""` и `unknown task type` при незарегистрированном), `404`, `409` (`message: "failed update task"`, `description: "conflict"`).

Если задача выполняется в момент `PATCH`, изменения записываются в БД, а в очередь обновлённая версия попадёт после завершения текущего запуска.

### 4.5 `DELETE /tasks/{id}` — удалить

```bash
sch -X DELETE $API/tasks/12
```

```http
HTTP/1.1 204 No Content
```

Ответ без тела. `404`, если задачи нет. Выполняющийся запуск не прерывается; события по завершении запишутся «в никуда» (строки уже нет) и попадут в лог как ошибки обработки. История запусков (`task_runs`) удаляется вместе с задачей (`ON DELETE CASCADE`).

### 4.6 `POST /tasks/{id}/enable` / `POST /tasks/{id}/disable`

```bash
sch -X POST $API/tasks/12/disable
sch -X POST $API/tasks/12/enable
```

Ответ `200` с объектом задачи.

- `disable`: `enabled=false`, `status=DISABLED`, блокировка снимается, задача убирается из очереди. Текущий запуск (если идёт) не прерывается.
- `enable`: `enabled=true`, `status=PENDING`. `nextRunAt` **не меняется**: если он в прошлом, задача выполнится сразу. Чтобы отложить — сначала `PUT` с `intervalSec`.

### 4.7 `POST /tasks/{id}/run` — запустить сейчас

```bash
sch -X POST $API/tasks/12/run
```

```http
HTTP/1.1 202 Accepted
Location: /api/v1/tasks/12
```

Устанавливает `nextRunAt = now`, `status = PENDING` и кладёт задачу в очередь; планировщик заберёт её в ближайшие миллисекунды. Ответ — задача **до** запуска (статус `PENDING`); результат нужно опрашивать через `GET` — адрес тот же, что в заголовке `Location`.

Ошибки:

| Код | Когда |
|---|---|
| `400` | задача выключена (`message: "failed run task"`, `description: "invalid argument"`) |
| `404` | нет такой задачи |
| `409` | задача уже выполняется (`description: "conflict"`) |

Завершившаяся одноразовая задача выключена (`DISABLED`), поэтому прямой `/run` вернёт `400`: сначала `POST /tasks/{id}/enable`, затем `/run`.

### 4.8 `GET /tasks/{id}/runs` — история запусков

```bash
sch "$API/tasks/12/runs?limit=20&offset=0&fields=id,status,startedAt,finishedAt,error"
```

```json
{
  "status": "success",
  "data": {
    "items": [
      { "id": 41, "taskId": 12, "startedAt": 1791748800, "finishedAt": 1791748802,
        "status": "FAILED", "error": "exit error: exit status 1", "outputHead": "..." }
    ],
    "meta": { "limit": 20, "offset": 0, "total": 1 }
  }
}
```

Каждая завершившаяся попытка запуска пишется в таблицу `task_runs`. Поля записи:

| Поле | Тип | Описание |
|---|---|---|
| `id` | int | Идентификатор записи. |
| `taskId` | int | Задача. |
| `startedAt` | int \| null | Unix-секунды старта запуска. |
| `finishedAt` | int | Unix-секунды завершения. |
| `status` | string | `SUCCESS`, `FAILED` или `INTERRUPTED`. |
| `error` | string \| null | Текст ошибки для `FAILED`. |
| `outputHead` | string \| null | Начало вывода (максимум 64 КиБ, дальше — пометка `...(truncated)`), как в runtime-логе. |

Пагинация (`limit`/`offset`) и `fields=` — как у `GET /tasks`. Сортировка: свежие первыми (`id DESC`). Нет задачи → `404`.

`INTERRUPTED` — запуск, прерванный остановкой процесса (после grace-периода); задача при этом возвращается в `PENDING` и выполнится после рестарта. Запуски, остановленные как `task_unsupported` (нет исполнителя для типа), в историю **не пишутся**: исполнение не начиналось, факт фиксируется состоянием задачи (`DISABLED` + `lastError`). При удалении задачи её история удаляется вместе с ней (`ON DELETE CASCADE`).

### 4.9 `GET /health` / `GET /ready` — мониторинг

Публичные ручки (без `X-PRIVATE-TOKEN` и проверки IP), живут под тем же префиксом `/api/v1`. Envelope не используется.

```bash
curl -sS http://127.0.0.1:8080/api/v1/health
curl -sS http://127.0.0.1:8080/api/v1/ready
```

- `GET /health` — liveness: процесс жив. Всегда `200` и `{"status":"ok"}`, зависимости не проверяются.
- `GET /ready` — readiness: пинг БД с таймаутом 2 с. Доступна → `200` `{"status":"ok"}`; нет → `503` `{"status":"error","description":"database unavailable"}`.

---

## 5. Типовые сценарии

### Создать, дождаться выполнения, посмотреть результат

```bash
ID=$(sch -X POST $API/tasks -d '{"name":"date-job","type":"shell","intervalSec":60,"config":{"command":"date"}}' | jq -r .data.id)
sleep 65
sch "$API/tasks/$ID?fields=status,lastRunAt,lastError,nextRunAt"
```

Вывод команды в API не возвращается — он в runtime-логе (`shell task output | task_id = …`).

### Разовый запуск внешнего вебхука

```bash
sch -X POST $API/tasks -d '{
  "name": "hook-now",
  "type": "http",
  "intervalSec": 0,
  "config": { "url": "https://example.org/hook", "command": "rebuild", "params": {"env": "prod"}, "expected_statuses": [200, 202] }
}'
# тело запроса уйдёт как {"command":"rebuild","params":{"env":"prod"}}
```

После успеха задача станет `enabled=false`, `status=SUCCESS`. Повторить — `POST /tasks/{id}/run` вернёт `400` (задача выключена), поэтому сначала `enable`, потом `run`, либо `PATCH {"enabled": true}` → задача выполнится сразу, т.к. `nextRunAt` в прошлом.

### Найти все упавшие задачи

```bash
sch "$API/tasks?status=FAILED&fields=id,name,lastError,lastRunAt"
```

### Временно остановить всё

```bash
for id in $(sch "$API/tasks?enabled=true&fields=id" | jq -r '.data.items[].id'); do
  sch -X POST $API/tasks/$id/disable > /dev/null
done
```

---

## 6. Сводка кодов ошибок

| Код | `description` | Причины |
|---|---|---|
| `400` | `invalid argument` | невалидный JSON, нарушены правила полей, невалидный `config`, неизвестный `type`, невалидные query-параметры, `run` выключенной задачи |
| `401` | `unauthorized` | нет/неверный `X-PRIVATE-TOKEN`, не настроен `APP_KEY` |
| `403` | `forbidden` | IP не в `APP_ALLOW_IP`, allowlist пуст |
| `404` | `not found` | нет задачи с таким `id` |
| `405` | — | метод не поддерживается маршрутом (например, `PUT /tasks/{id}` — используйте `PATCH`); отдаёт роутер, не envelope |
| `409` | `conflict` | `name` занят другим телом при `POST`; `name` занято при `PATCH`; `run` выполняющейся задачи |
| `415` | `unsupported media type` | `POST`/`PATCH` без `Content-Type: application/json` |
| `500` | `internal server error` | ошибка БД, паника в обработчике; детали — в api-логе с тем же `X-Request-ID` |
| `503` | — | `GET /ready`: БД недоступна (ответ без envelope) |

Коды успеха: `200` (чтение, обновление, уже существующая задача при `POST`), `201` (создана), `202` (запуск принят), `204` (удалено).
