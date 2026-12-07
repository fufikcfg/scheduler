# scheduler

Планировщик задач. Задачи лежат в PostgreSQL, sync подхватывает их в очередь, worker выполняет handler по полю `type`.

## Требования

- Go
- PostgreSQL

Миграции встроены в бинарник (goose как библиотека): отдельный CLI goose не нужен.

## Запуск

Скопировать env.example или settings.xml, сгенерировать ключ, поднять схему и запустить приложение.

Linux:

```bash
make xml
make env
make key-generate-xml
make key-generate-env
make migrate
make seed
make run
```

Windows:

```bat
Makefile.bat xml
Makefile.bat env
Makefile.bat key-generate-xml
Makefile.bat key-generate-env
Makefile.bat migrate
Makefile.bat seed
Makefile.bat run
```

- `xml` — `settings/settings.xml.example` → `settings.xml`
- `env` — `settings/.env.example` → `.env`
- `key-generate-xml` — пишет ключ в `<APP_KEY>` в `settings.xml`
- `key-generate-env` — пишет `APP_KEY` в `.env`
- `migrate` — `scheduler migrate up` (DDL из `internal/migrations/*.sql`)
- `create-migration` — новая миграция `internal/migrations/<timestamp>_<name>.sql` (`make create-migration name=create_name_table`)
- `seed` — `scheduler seed` (тестовые данные из `internal/migrations/seed/`)

```xml
<db>
  <DB_HOST>localhost</DB_HOST>
  <DB_PORT>5432</DB_PORT>
  ...
</db>
```

```env
DB_HOST=localhost
DB_PORT=5432
```

`settings.xml`, `.env`. Секции: `db`, `app`, `service`, `logs`.

Перед `migrate` должна существовать БД из `DB_NAME` (по умолчанию `scheduler`).  
Пустые теги в `settings.xml` не затирают значения из `.env`.

## Миграции и тестовые данные

### Миграции схемы

`make migrate` — сокращение для `make migrate-up`. Остальные команды:

| Linux | Windows | Действие |
|---|---|---|
| `make migrate-up` | `Makefile.bat migrate-up` | Применить все новые миграции |
| `make migrate-down` | `Makefile.bat migrate-down` | Откатить одну последнюю миграцию |
| `make migrate-reset` | `Makefile.bat migrate-reset` | Откатить все миграции |
| `make migrate-refresh` | `Makefile.bat migrate-refresh` | Откатить все миграции и применить их заново |
| `make migrate-status` | `Makefile.bat migrate-status` | Показать состояние миграций |
| `make migrate-version` | `Makefile.bat migrate-version` | Показать текущую версию схемы |

До конкретной версии включительно:

```bash
make migrate-up-to version=20260804172809
make migrate-down-to version=20260804172809
```

```bat
Makefile.bat migrate-up-to 20260804172809
Makefile.bat migrate-down-to 20260804172809
```

Те же действия доступны напрямую бинарнику: `scheduler migrate up|down|reset|refresh|status|version` и `scheduler migrate up-to|down-to <version>`.

**Внимание:** `down`, `down-to`, `reset` и `refresh` выполняют goose Down-миграции и могут удалить таблицы вместе с данными. `refresh` пересоздаёт только схему; общий seed и adhoc-данные автоматически не применяет.

### Seed и adhoc-данные

Общий тестовый набор применяется через `make seed` / `Makefile.bat seed`. На проде его не запускайте.

Разовые отладочные наборы лежат в `internal/migrations/seed/adhoc/` и применяются отдельно:

```bash
make seed-adhoc name=fix_tasks
make seed-adhoc name=py_tasks
make seed-adhoc name=py_tasks_windows
```

```bat
Makefile.bat seed-adhoc fix_tasks
Makefile.bat seed-adhoc py_tasks
Makefile.bat seed-adhoc py_tasks_windows
```

Команда без имени выводит список доступных наборов. Файл выполняется в одной транзакции, не попадает в общий seed и не получает записи в таблице версий. Повторное применение безопасно только для идемпотентного SQL, например с `ON CONFLICT (name) DO NOTHING`.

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
make build-dist VERSION=0.1.0                       # без storage
make build-dist VERSION=0.1.0 STORAGE=scripts/py    # только storage/scripts/py
make build-dist VERSION=0.1.0 STORAGE=dir1,dir2/nested
make build-dist VERSION=0.1.0 STORAGE=all           # весь storage
make build-dist                                     # версия из CHANGELOG.md, без storage
```

```bat
Makefile.bat build-dist 0.1.0
Makefile.bat build-dist 0.1.0 scripts/py
Makefile.bat build-dist 0.1.0 "dir1,dir2/nested"
Makefile.bat build-dist 0.1.0 all
```

`STORAGE` — пустое значение, `all` или список подкаталогов `storage/` через запятую. Пути указываются с `/`, относительно `storage/`; абсолютные пути, `..` и несуществующие каталоги отклоняются. При повторной сборке старый `dist/<version>/storage` удаляется перед копированием выбранного набора. Локальная `make build` по-прежнему копирует весь `storage`.

Версия вшивается в бинарник (`-ldflags -X …/cli.Version`): `scheduler version` или `scheduler --version` её печатает. Windows-скрипты дополнительно генерируют `resource_windows_amd64.syso` через `goversioninfo`, поэтому версия, имя продукта и имя исходного файла видны в свойствах `scheduler.exe`. Описание ресурса и текущая версия находятся в корневом `versioninfo.json`; перед релизом её обновляют вместе с `CHANGELOG.md`. Сгенерированный `.syso` удаляется сразу после сборки.

В артефакт копируются только те конфиги, которые есть в корне: `.env` и/или `settings.xml`. Недостающие файлы из примеров не создаются; при повторной сборке в тот же каталог отсутствующий в корне конфиг удаляется из результата. Если в корне нет ни одного конфига, сборка завершается ошибкой. При `APP_BIN=service` на Windows дополнительно кладутся `scripts/service_*.bat`.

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

Команды бинарника: `task list|get|create|update|delete|enable|disable|run`, `migrate up|down|reset|refresh|status|version`, `migrate up-to|down-to <version>`, `seed`, `seed:adhoc`, `version` (или `--version`), `install`, `uninstall`, `start`, `stop`, `restart`. Команды `task` вызывают HTTP API уже запущенного процесса (`APP_SERVER_URL`, `APP_KEY`) и не поднимают второй планировщик.

## Переменные в `.env`

| Переменная | Зачем |
|---|---|
| `APP_KEY` | Токен API (`X-PRIVATE-TOKEN`). Пустой → все запросы 401 |
| `APP_ALLOW_IP` | CSV IP allowlist. Пустой → deny-all (403) |
| `APP_NAME` | Имя в файлах логов (default `scheduler`) |
| `APP_BIN` | Режим сборки: `binary` или `service` |
| `APP_SYNC_LOOP` | Как часто сверяться с базой |
| `APP_LOCK_TIMEOUT` | Через сколько снимать зависшую блокировку |
| `APP_WORKER_LIMIT` | Число worker |
| `APP_JOB_BUFFER` | Размер очереди jobs |
| `APP_SERVER_URL` | Адрес HTTP |
| `APP_SERVER_HTTP_TIMEOUT` | Таймаут остановки сервера |
| `APP_API_MAX_LIMIT` | Потолок `?limit=`; пусто → по умолчанию 100 |
| `DB_HOST` | Хост PostgreSQL |
| `DB_PORT` | Порт PostgreSQL |
| `DB_NAME` | Имя базы |
| `DB_USER` | Пользователь |
| `DB_PASSWORD` | Пароль |
| `DB_TIMEOUT` | Таймаут операций с БД |
| `LOGGER_LEVEL` | Уровень логов (`DEBUG`/`INFO`/`WARN`/`ERROR`) |
| `LOGGER_PATH` | Каталог логов (default `logs`) |
| `LOGGER_MAX_SIZE_MB` | Макс. размер файла лога в МБ (default `10`), затем ротация |
| `LOGGER_FORMAT` | `inline` (default, стандарт) или `console` (удобно для `Makefile.bat run` + Ctrl+C) |

Логи: `YYYY-MM-DD_HH-MM-SS_<app>_<pid>_api.log` (HTTP) и `..._<pid>_runtime.log` (остальное).

**Форматы логов:**
- `inline` (по умолчанию) — стандартный однострочный: `[yyyy/MM/dd hh:mm:ss][Level]: message = … | key = value`
- `console` — вывод zap без кастомного формата (удобен при `Makefile.bat run` и остановке Ctrl+C на Windows):  
  `2026-10-07 11:38:29.200	DEBUG	loops/scheduler.go:130	executing task	{"task_id": 3}`

Уровни: Debug, Info, Warning, Error, Critical.

Скрипты лежат в `scripts/linux` и `scripts/win`.

## HTTP API

Префикс: `/api/v1`:

```json
{ "status": "success", "data": { ... } }
{ "status": "error", "data": { "message": "...", "code": 400, "description": "...", "fields": [] } }
```

Auth на `/api/*`: заголовок `X-PRIVATE-TOKEN` = `APP_KEY`, со списком IP в `APP_ALLOW_IP`.

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/tasks` | Список. Query: `enabled`, `type`, `status`, `limit` (опц.), `offset`, `fields` |
| `GET` | `/tasks/{id}` | Одна задача. Query: `fields` |
| `POST` | `/tasks` | Создать. Повтор с тем же `name` возвращает уже существующую задачу (HTTP 200, без второй записи) |
| `PATCH` | `/tasks/{id}` | Обновить переданные поля |
| `DELETE` | `/tasks/{id}` | Удалить |
| `POST` | `/tasks/{id}/enable` | Включить |
| `POST` | `/tasks/{id}/disable` | Выключить |
| `POST` | `/tasks/{id}/run` | Поставить запуск на сейчас |

Список:

```http
GET /api/v1/tasks?limit=50&offset=15&fields=id,name,status
X-PRIVATE-TOKEN: <APP_KEY>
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
X-PRIVATE-TOKEN: <APP_KEY>

{
  "name": "echo job",
  "type": "shell",
  "intervalSec": 30,
  "enabled": false,
  "config": {"command": "echo", "args": ["hi"]}
}
```

`name` и `type` обязательны, `intervalSec` ≥ 0. `name` уникален: первый `POST` отвечает 201, повторный с тем же именем — 200 и ту же задачу, даже если тело отличается. Смена имени на уже занятое — 409. `enabled` опционален (default `true`). Ошибка валидации — HTTP 400 + `data.fields`; неизвестный id — 404; неверный ключ — 401; IP не в allowlist — 403.

Типы:

- `shell` — локальная команда: `command`, `args`, `work_dir`, `timeout_seconds`
- `http` — HTTP-запрос. Можно передать `url`, `command` и `params`: уйдёт JSON `{"command":"...","params":...}`

`intervalSec = 0` означает один запуск. После успеха такая задача выключается.

## Docker

```bash
docker compose up -d                       # только PostgreSQL
docker compose --profile app up -d --build # PostgreSQL + приложение (миграции применятся при старте)
```

Подробнее: [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md), раздел «Docker».

## Тесты

```bash
make test    # то же самое: go test ./...
```

`tests/` — три уровня:

- чистые функции и сервис с заглушками (`tests/schedule`, `tests/service`, `tests/workers`, …) — БД не нужна;
- `tests/httpapi` — HTTP end-to-end через `httptest`: реальные роутер, middleware и сервис, репозиторий замокан в памяти;
- `tests/integration` — репозиторий поверх живого PostgreSQL. Читают DSN из `DATABASE_URL`; без переменной скипаются, так что обычный `go test ./...` проходит и без базы.

Интеграционные гоняются на **отдельной throwaway-БД** (миграции накатываются тестом, таблицы очищаются) — dev-базу в `DATABASE_URL` не подставлять:

```bash
# создать пустую базу один раз, например scheduler_test
DATABASE_URL="postgres://postgres1:postgres1@localhost:5432/scheduler_test?sslmode=disable" \
  go test -race ./tests/integration/ ./tests/httpapi/
```

## Линт

```bash
make lint    # golangci-lint run ./... (конфиг .golangci.yml, build-тег service)
golangci-lint run --build-tags= ./...   # вариант без тегов (код за //go:build !service)
```

Линтеры: дефолтный набор golangci-lint v2 (`errcheck`, `govet`, `staticcheck`, `ineffassign`, `unused`) + `gocritic` и `revive`. Бинарь ставится через `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest`; в CI — `golangci/golangci-lint-action@v9` (оба варианта тегов).

## Документация

- [docs/README.md](docs/README.md) — карта всей документации
- [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) — развёртывание, сборка и версии, Docker, systemd, Windows-служба, диагностика
- [docs/CONFIGURATION.md](docs/CONFIGURATION.md) — приоритет источников настроек и справочник переменных
- [docs/API.md](docs/API.md) — HTTP API с примерами
- [docs/TASK_TYPES.md](docs/TASK_TYPES.md) — формат `config` для типов задач
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — компоненты и жизненный цикл задачи
