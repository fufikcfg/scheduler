# scheduler

Планировщик задач. Задачи лежат в PostgreSQL, sync подхватывает их в очередь, worker выполняет handler по полю `type`.

## Требования

- Go
- PostgreSQL
- [goose](https://github.com/pressly/goose) для миграций

## Запуск

Скопировать env, сгенерировать ключ, поднять схему и запустить приложение.

Linux:

```bash
make env
make key-generate
make migrate
make run
```

Windows (из корня репозитория):

```bat
Makefile.bat env
Makefile.bat key-generate
Makefile.bat migrate
Makefile.bat run
```

`env` копирует `settings/.env.example` в `.env`. `key-generate` записывает `APP_KEY`. Сервер слушает `APP_SERVER_URL`, по умолчанию `:8080`.

Перед `migrate` должна существовать БД из `DB_NAME` (по умолчанию `scheduler`).

## Сборка

Режим задаётся в `.env` через `APP_BIN`:

| Значение | Результат |
|---|---|
| `binary` | обычный бинарник |
| `service` | бинарник со поддержкой Windows-службы + скрипты в `scripts/` |

Локальная сборка → `bin/`:

```bash
make build
```

```bat
Makefile.bat build
```

Релизная сборка → `dist/<version>/`:

```bash
make build-dist VERSION=0.1.0
```

```bat
Makefile.bat build-dist 0.1.0
```

В артефакт копируется `.env`. При `APP_BIN=service` на Windows дополнительно кладутся `scripts/service_*.bat`.

## Windows-служба

Нужен `APP_BIN=service`. Скрипты запрашивают права администратора и вызывают рядом лежащий `scheduler.exe`.

```bat
Makefile.bat build
Makefile.bat service-install
Makefile.bat service-start
Makefile.bat service-stop
Makefile.bat service-uninstall
```

Либо из каталога сборки:

```bat
bin\scripts\service_install.bat
bin\scripts\service_start.bat
bin\scripts\service_stop.bat
bin\scripts\service_uninstall.bat
```

Команды бинарника: `install`, `uninstall`, `start`, `stop`, `restart`.

## Переменные в `.env`

| Переменная | Зачем |
|---|---|
| `APP_KEY` | API-ключ (`X-API-Key`). Пустой → все запросы 401 |
| `APP_ALLOW_IP` | CSV IP allowlist. Пустой → deny-all (403) |
| `APP_NAME` | Имя в файлах логов (default `scheduler`) |
| `APP_BIN` | Режим сборки: `binary` или `service` |
| `APP_SYNC_LOOP` | Как часто сверяться с базой |
| `APP_LOCK_TIMEOUT` | Через сколько снимать зависшую блокировку |
| `APP_WORKER_LIMIT` | Число worker |
| `APP_JOB_BUFFER` | Размер очереди jobs |
| `APP_TIMEZONE` | Часовой пояс |
| `APP_SERVER_URL` | Адрес HTTP |
| `APP_SERVER_HTTP_TIMEOUT` | Таймаут остановки сервера |
| `APP_API_MAX_LIMIT` | Опциональный потолок `?limit=`; пусто = без ограничения |
| `DB_HOST` | Хост PostgreSQL |
| `DB_PORT` | Порт PostgreSQL |
| `DB_NAME` | Имя базы |
| `DB_USER` | Пользователь |
| `DB_PASSWORD` | Пароль |
| `DB_TIMEOUT` | Таймаут операций с БД |
| `LOGGER_LEVEL` | Уровень логов (`DEBUG`/`INFO`/`WARN`/`ERROR`) |
| `LOGGER_PATH` | Каталог логов (default `logs`) |
| `LOGGER_MAX_SIZE_MB` | Макс. размер файла лога в МБ (default `10`), затем ротация |

Логи: `YYYY-MM-DD__HH-MM-SS_<app>_.api.log` (HTTP) и `..._.runtime.log` (остальное).  
Строка: `[yyyy/MM/dd hh:mm:ss][Level]: message = … | key = value`. Уровни: Debug, Info, Warning, Error, Critical.

Скрипты лежат в `scripts/linux` и `scripts/win`.

## HTTP API

Префикс: `/api/v1`. Все тела и JSON — **camelCase**. Каждый ответ:

```json
{ "status": "success", "data": { ... } }
{ "status": "error", "data": { "message": "...", "code": 400, "description": "...", "fields": [] } }
```

Auth на все `/api/*`: заголовок `X-API-Key` = `APP_KEY`, IP клиента ∈ `APP_ALLOW_IP`.

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/tasks` | Список. Query: `enabled`, `type`, `status`, `limit` (опц.), `offset`, `fields` |
| `GET` | `/tasks/{id}` | Одна задача. Query: `fields` |
| `POST` | `/tasks` | Создать |
| `PUT` | `/tasks/{id}` | Обновить переданные поля |
| `DELETE` | `/tasks/{id}` | Удалить |
| `POST` | `/tasks/{id}/enable` | Включить |
| `POST` | `/tasks/{id}/disable` | Выключить |
| `POST` | `/tasks/{id}/run` | Поставить запуск на сейчас |

Список:

```http
GET /api/v1/tasks?limit=50&offset=15&fields=id,name,status
X-API-Key: <APP_KEY>
```

```json
{
  "status": "success",
  "data": {
    "items": [{ "id": "1", "name": "echo job", "status": "IDLE" }],
    "meta": { "limit": 50, "offset": 15, "total": 120 }
  }
}
```

Пример создания:

```http
POST /api/v1/tasks
Content-Type: application/json
X-API-Key: <APP_KEY>

{
  "name": "echo job",
  "type": "shell",
  "intervalSec": 30,
  "enabled": false,
  "config": {"command": "echo", "args": ["hi"]}
}
```

`name` и `type` обязательны, `intervalSec` ≥ 0. `enabled` опционален (default `true`). Ошибка валидации — HTTP 400 + `data.fields`; неизвестный id — 404; неверный ключ — 401; IP не в allowlist — 403.

Типы:

- `shell` — локальная команда: `command`, `args`, `work_dir`, `timeout_seconds`
- `http` — HTTP-запрос. Можно передать `url`, `command` и `params`: уйдёт JSON `{"command":"...","params":...}`

`intervalSec = 0` означает один запуск. После успеха такая задача выключается.
