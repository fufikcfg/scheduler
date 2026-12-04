# Типы задач и формат `config`

Поле `type` задачи выбирает исполнителя из реестра (`internal/tasks/executor/registry.go`); `config` — JSON, который этот исполнитель валидирует при создании/обновлении задачи и разбирает перед каждым запуском.

Общие правила для всех типов:

- `config` обязателен и должен быть одним JSON-объектом.
- Неизвестные ключи запрещены (`DisallowUnknownFields`) — опечатка в имени поля даст `400` при создании.
- Ключи в `config` — `snake_case` (в отличие от camelCase в полях самой задачи).
- Один запуск ограничен `timeout_seconds` (по умолчанию 30 с). По истечении — последний результат `FAILED` (`lastStatus`).
- Исполнитель получает **копию** задачи на момент claim: изменение `config` через `PUT` во время выполнения повлияет только на следующий запуск.
- При остановке процесса выполняющейся задаче даётся grace-период `APP_SHUTDOWN_GRACE` (по умолчанию 30 с). Если она не завершилась — процесс убивается, но задача **не** помечается `FAILED`: она возвращается в `PENDING` с `next_run_at = now` и выполнится сразу после старта.

Зарегистрированные типы: `shell`, `http`.

---

## `shell` — локальная команда

> **Исполнитель выключен по умолчанию.** Shell-задача — это удалённое выполнение произвольной команды для любого, у кого есть токен API. Управляется опцией `APP_EXECUTORS_ALLOWED` (тип должен присутствовать в мапе; `{}` разрешает все типы), а при её отсутствии — устаревшим флагом `APP_ALLOW_SHELL_TASKS=true`. Без них создать shell-задачу нельзя (`type` не проходит валидацию), а существующие при запуске получают `task_unsupported` → `DISABLED`. См. [CONFIGURATION.md](CONFIGURATION.md).

Запускает процесс через `exec.Command` **без оболочки**: `command` — исполняемый файл (ищется в `PATH` процесса scheduler), `args` — аргументы как есть. Переменные окружения, пайпы, подстановки `$(...)` работают только если явно вызвать оболочку (`bash -c "..."`, `cmd /C "..."`).

| Поле | Тип | Обяз. | По умолчанию | Описание |
|---|---|---|---|---|
| `command` | string | да | — | Исполняемый файл или имя в `PATH` |
| `args` | string[] | нет | `[]` | Аргументы |
| `work_dir` | string | нет | cwd процесса | Рабочий каталог команды |
| `timeout_seconds` | int ≥ 0 | нет | `30` | Таймаут; по истечении процесс убивается |

Результат (пишется в `lastStatus`, `status` остаётся `PENDING`/`DISABLED`):

- Код возврата `0` → `SUCCESS`.
- Ненулевой код, таймаут, не найден файл → `FAILED`, `lastError` вида `exit error: exit status 1`, `exit error: signal: killed`, `exit error: exec: "foo": executable file not found in $PATH`.
- stdout+stderr пишутся в runtime-лог (`task output | task_id = N | output = …`), в БД не сохраняются; в лог и событие попадают первые 64 КиБ вывода, дальше — пометка `...(truncated)`.

Примеры:

```json
{ "command": "date", "args": ["+%Y-%m-%d %H:%M:%S"] }
```

```json
{ "command": "bash", "args": ["-c", "pg_dump mydb | gzip > /backups/$(date +%F).sql.gz"], "timeout_seconds": 600 }
```

```json
{ "command": "/opt/app/bin/cleanup", "args": ["--days", "30"], "work_dir": "/opt/app" }
```

Windows:

```json
{ "command": "cmd", "args": ["/C", "dir C:\\data"] }
```

```json
{ "command": "powershell", "args": ["-NoProfile", "-Command", "Get-Date"] }
```

Особенности:

- Процесс наследует окружение scheduler. Под Windows-службой (обычно `LocalSystem`) `PATH` и профиль отличаются от пользовательских — указывайте полные пути. Передача своих `env` пока не поддерживается (CHECKLIST #10).
- Команда выполняется с правами пользователя, от которого запущен scheduler. Доступ к API фактически означает возможность выполнить произвольную команду на хосте — поэтому исполнитель по умолчанию выключен, а `APP_KEY` и `APP_ALLOW_IP` нужно защищать.

### Ограничения через `APP_EXECUTORS_ALLOWED`

Если тип `shell` разрешён в `APP_EXECUTORS_ALLOWED` с непустыми ограничениями, они проверяются при создании/обновлении задачи (ошибка `400`, поля `config.command` / `config.work_dir`):

```json
{ "shell": { "command": ["php", "php.exe"], "work_dir": ["C:\\Projects\\weboffice", "/srv/jobs"] } }
```

- `command` — разрешены только перечисленные команды. Сравнение по базовому имени (`filepath.Base`): полный путь `C:\php\php.exe` совпадёт с записью `php.exe`. На Windows регистр не важен; суффикс `.exe` не отрезается — перечисляйте нужные варианты явно. Пустой список — любая команда.
- `work_dir` — `work_dir` задачи обязан быть абсолютным путём внутри одного из разрешённых каталогов (сам корень тоже разрешён). Сравнение по элементам пути: `C:\Projects\weboffice2` **не** пройдёт за разрешённый `C:\Projects\weboffice`, `..`-выход тоже отсекается. Симлинки не разрешаются — каталог, уходящий по симлинку наружу, считается внутри корня. Если ограничение задано, а `work_dir` в конфиге задачи не указан — задача отклоняется: фактический cwd процесса заранее неизвестен (зависит от способа запуска scheduler), поэтому выбран безопасный вариант. Пустой список — любой каталог.
- `args` **не валидируется**: надёжно проверить аргументы невозможно — шаблоны и вызовы оболочки (`bash -c "..."`, `cmd /C "..."`) делают любую проверку бессмысленной. Записывать `args` в `APP_EXECUTORS_ALLOWED` тоже нельзя: неизвестное поле ограничения роняет загрузку конфигурации. Идеи на будущее (не реализовано): allowlist regexp-паттернов на объединённую командную строку; запрет интерпретаторов (`bash`, `cmd`, `powershell`) в `command`, чтобы команда не могла спрятать произвольный код в аргументах.

---

## `http` — HTTP-запрос

| Поле | Тип | Обяз. | По умолчанию | Описание |
|---|---|---|---|---|
| `url` | string | да | — | Абсолютный `http://` или `https://` URL с хостом |
| `method` | string | нет | `POST` | `GET`, `HEAD`, `POST`, `PUT`, `PATCH`, `DELETE` (регистр не важен) |
| `headers` | object<string,string> | нет | — | Дополнительные заголовки; перекрывают `User-Agent` и `Content-Type` по умолчанию. Имена/значения без `\r\n` |
| `body` | any JSON | нет | — | Тело запроса как есть (объект, массив, строка…). Несовместимо с `command` |
| `command` | string | нет | — | Упрощённый формат тела: отправится `{"command": "<command>", "params": <params>}` |
| `params` | string \| array \| object | нет | `[]` (если задан `command`) | Параметры для `command` |
| `timeout_seconds` | int ≥ 0 | нет | `30` | Таймаут всего запроса |
| `expected_statuses` | int[] (100–599) | нет | любой `2xx` | Какие HTTP-коды считать успехом |

Как формируется запрос:

1. Тело: `body`, если задано и не `null`; иначе, если задан `command` или `params`, — объект `{"command":…, "params":…}`; иначе тела нет.
2. Заголовки: `User-Agent: scheduler`; при наличии тела и отсутствии своего — `Content-Type: application/json`; затем `headers`.
3. Редиректы: до 5, только на `http`/`https`.
4. Ответ читается не более 1 МиБ; в лог попадают первые 4096 байт.

Результат:

- Код ответа в `expected_statuses` (или `2xx` по умолчанию) → `SUCCESS`.
- Иначе → `FAILED`, `lastError`: `unexpected status 503: <начало тела>`.
- Сетевые ошибки/таймаут → `FAILED`, `lastError`: `http request: Post "…": context deadline exceeded`.
- В runtime-лог: `task output | task_id = N | status_code = 200 | output = …`.

Примеры:

Проверка доступности (`GET`, успех только на 200):

```json
{ "url": "https://example.org/health", "method": "GET", "expected_statuses": [200], "timeout_seconds": 5 }
```

Вебхук с произвольным телом и авторизацией:

```json
{
  "url": "https://api.example.org/jobs",
  "method": "POST",
  "headers": { "Authorization": "Bearer abc123", "X-Source": "scheduler" },
  "body": { "job": "reindex", "full": true },
  "timeout_seconds": 120
}
```

Формат `command/params` (тело `{"command":"rebuild","params":{"env":"prod"}}`):

```json
{ "url": "https://api.example.org/rpc", "command": "rebuild", "params": { "env": "prod" } }
```

`PUT` без тела:

```json
{ "url": "https://api.example.org/cache/flush", "method": "PUT", "expected_statuses": [200, 204] }
```

Ошибки валидации (при `POST /tasks` и `PATCH /tasks/{id}` возвращаются в `fields` ответа `400`):

| Поле (`name`) | Текст (`message`) | Причина |
|---|---|---|
| `config.url` | `http config.url must be an absolute http(s) URL` | нет схемы/хоста, не http(s) |
| `config.method` | `http config.method is not supported` | метод вне списка |
| `config.body` | `http config.body and config.command are mutually exclusive` | заданы оба |
| `config.params` | `http config.params must be a string, array, or object` | `params` — число/bool |
| `config.headers` | `http config.headers contains an empty name` / `contain invalid characters` | плохие заголовки |
| `config.expected_statuses` | `http config.expected_statuses contains invalid status N` | код вне 100–599 |
| `config` | `http config is not valid JSON: …` / `config is required` | формат |

---

## Как добавить новый тип

1. Реализовать интерфейс `executor.Executor` (`internal/tasks/executor/common.go`):
   - `ValidateConfig(config *string) error` — проверка при создании/обновлении; ошибки полей возвращать как `apperr.NewValidationError(apperr.FieldError{Name: "config.<field>", …})`, тогда они попадут в `fields` ответа `400`;
   - `Execute(ctx, task) (Result, error)` — работа; ненулевой `error` означает провал, `Result.Output`/`Result.Meta` залогирует воркер в любом случае.
2. Зарегистрировать в `internal/app/wire.go`: `registry.Register("<type>", handler.NewXxxHandler())`.
3. Значение `type` в задаче — ключ регистрации.

События жизненного цикла (`task_started`/`task_finished`/`task_failed`/`task_interrupted`) и логирование вывода — зона ответственности воркера (`internal/workers`), исполнителю они не нужны. Задача с типом, которого нет в реестре, выключается (`DISABLED` + `lastError`), а не перезапускается.
