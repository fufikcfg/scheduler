# Развёртывание и эксплуатация

Содержание: [Требования](#1-требования) · [Быстрый старт](#2-быстрый-старт-разработка) · [Сборка](#3-сборка) · [Linux](#4-linux-прод) · [Windows-служба](#5-windows-служба) · [Docker](#6-docker) · [Миграции](#7-миграции) · [Обновление](#8-обновление-версии) · [Эксплуатация](#9-эксплуатация) · [Диагностика](#10-диагностика)

---

## 1. Требования

| Компонент | Версия | Зачем |
|---|---|---|
| Go | ≥ 1.26 (см. `go.mod`) | сборка |
| PostgreSQL | 13+ (в `compose.yaml` — 17) | хранилище задач |
| [goose](https://github.com/pressly/goose) | v3 | миграции: `go install github.com/pressly/goose/v3/cmd/goose@latest` |
| `openssl` | любая | генерация `APP_KEY` (скрипты `key_generate_*`) |
| `python3` | 3.x | только для `make key-generate-xml` (правка `settings.xml`) |
| Docker + Compose | опционально | локальный PostgreSQL |

Исполняемые файлы для `shell`-задач (`bash`, `pg_dump`, …) должны быть доступны пользователю, от которого запущен scheduler.

---

## 2. Быстрый старт (разработка)

```bash
git clone <repo> scheduler && cd scheduler

# 1. Настройки: достаточно одного .env (приоритет: окружение > .env > settings.xml, см. CONFIGURATION.md)
make env                      # settings/.env.example -> .env
make key-generate-env         # записать APP_KEY в .env
$EDITOR .env                  # DB_*, APP_ALLOW_IP, APP_SERVER_URL

# 2. PostgreSQL (вариант через Docker; читает DB_* из .env)
docker compose up -d

# 3. Схема
make migrate                  # goose up; БД из DB_NAME должна существовать

# 4. Запуск
make run                      # go mod tidy + go run (режим из APP_BIN)
```

Проверка:

```bash
source .env
curl -sS -H "X-PRIVATE-TOKEN: $APP_KEY" http://127.0.0.1:8080/api/v1/tasks | jq .
```

Остановка — `Ctrl+C` (повторный — принудительный выход).

Windows-аналоги: `Makefile.bat env`, `Makefile.bat key-generate-env`, `Makefile.bat migrate`, `Makefile.bat run`. На Windows для `make run` удобнее `LOGGER_FORMAT=console`.

Что делают остальные цели:

| Цель | Действие |
|---|---|
| `make xml` | `settings/settings.xml.example` → `settings.xml` |
| `make key-generate-xml` | записать `APP_KEY` в `<APP_KEY>` в `settings.xml` |
| `make key-generate` | синоним `key-generate-env` |
| `make build` | сборка в `bin/` |
| `make build-dist VERSION=x.y.z` | сборка в `dist/x.y.z/` |

---

## 3. Сборка

Режим задаётся `APP_BIN` в `.env`:

| `APP_BIN` | Команда | Результат |
|---|---|---|
| `binary` | `go build -o bin/scheduler ./cmd/schedulerapp` | обычный бинарник |
| `service` | `go build -tags service -o bin/scheduler ./cmd/schedulerapp` | бинарник с поддержкой Windows-службы |

```bash
make build                         # -> bin/scheduler, bin/.env, bin/settings.xml
make build-dist VERSION=0.2.0      # -> dist/0.2.0/scheduler, .env, settings.xml
```

Скрипты копируют в каталог сборки **оба** файла настроек (если какого-то нет — создают из примера). Непустой тег в `settings.xml` применяется только когда этой переменной нет в окружении и в `.env`. Пустой тег не затирает значение. Если оба файла заполнены по-разному, побеждает `.env`.

На Windows при `APP_BIN=service` в `bin/scripts/` дополнительно кладутся `service_*.bat`.

Кросс-сборка стандартная для Go:

```bash
GOOS=windows GOARCH=amd64 go build -tags service -o dist/scheduler.exe ./cmd/schedulerapp
GOOS=linux   GOARCH=amd64 CGO_ENABLED=0 go build -o dist/scheduler ./cmd/schedulerapp
```

### GitHub

Пуш в `main` и pull request запускают [`.github/workflows/ci.yml`](../.github/workflows/ci.yml): `go test -race`, `go vet` для обычной сборки и `-tags service`, кросс-сборка linux/amd64 и windows/amd64.

Тег `v*` (например `v0.1.0`) запускает [`.github/workflows/release.yml`](../.github/workflows/release.yml) и кладёт три архива в GitHub Release:

| Архив | Содержимое |
|---|---|
| `scheduler_<version>_linux_amd64.tar.gz` | `scheduler`, примеры `.env` и `settings.xml` |
| `scheduler_<version>_windows_amd64.zip` | `scheduler.exe` без режима службы, те же примеры |
| `scheduler_<version>_windows_amd64_service.zip` | `scheduler.exe` с `-tags service` и `scripts/service_*.bat` |

Локальный `.env` в архив не входит: на машине его создают из примера и заполняют `DB_*`, `APP_KEY`, `APP_ALLOW_IP`. Workflow не копирует бинарник на сервер — адреса машины в репозитории нет.

```bash
git tag v0.1.0
git push origin v0.1.0
```

---

## 4. Linux (прод)

### Раскладка

```
/opt/scheduler/
  scheduler          бинарник
  .env               настройки (chmod 600)
  logs/              LOGGER_PATH=logs
```

Бинарник ищет `.env`/`settings.xml` в текущем каталоге, в своём каталоге и в родительском — поэтому запускать можно из любого cwd, но проще задать `WorkingDirectory`.

### systemd unit

Файл `/etc/systemd/system/scheduler.service`:

```ini
[Unit]
Description=Task scheduler
After=network-online.target postgresql.service
Wants=network-online.target

[Service]
Type=simple
User=scheduler
Group=scheduler
WorkingDirectory=/opt/scheduler
ExecStart=/opt/scheduler/scheduler
Restart=on-failure
RestartSec=5s
# Приложение само завершает задачи и закрывает БД за <= 35 с (см. ARCHITECTURE.md §6)
TimeoutStopSec=45s
KillSignal=SIGTERM
# Логи дублируются в stdout; если достаточно файлов в logs/, можно отключить journal:
# StandardOutput=null

[Install]
WantedBy=multi-user.target
```

```bash
sudo useradd --system --home /opt/scheduler --shell /usr/sbin/nologin scheduler
sudo chown -R scheduler:scheduler /opt/scheduler && sudo chmod 600 /opt/scheduler/.env
sudo systemctl daemon-reload
sudo systemctl enable --now scheduler
sudo systemctl status scheduler
journalctl -u scheduler -f
```

Примечание: бинарник принимает аргументы `install|uninstall|start|stop|restart` (через `kardianos/service`, который на Linux умеет создавать systemd-unit), но имя службы содержит пробел (`Scheduler Service`), и этот путь на Linux не тестировался — используйте unit выше.

### Сетевая защита

- `APP_SERVER_URL=127.0.0.1:8080`, если API нужно только локально, либо закройте порт файрволом.
- `APP_ALLOW_IP` работает по адресу TCP-соединения: за reverse-proxy все запросы придут с IP прокси — в этом случае ограничивайте доступ на самом прокси, а в `APP_ALLOW_IP` укажите его адрес.
- TLS в приложении нет; при доступе извне ставьте nginx/caddy с TLS перед ним.

---

## 5. Windows-служба

1. В `.env`: `APP_BIN=service`, `LOGGER_FORMAT=inline`.
2. Собрать и установить (скрипты сами запросят права администратора):

```bat
Makefile.bat build
Makefile.bat service-install
Makefile.bat service-start
```

Либо из каталога сборки/дистрибутива:

```bat
bin\scripts\service_install.bat
bin\scripts\service_start.bat
bin\scripts\service_stop.bat
bin\scripts\service_uninstall.bat
```

Или напрямую бинарником (из консоли администратора): `scheduler.exe install|start|stop|restart|uninstall`.

Параметры службы: имя и отображаемое имя `Scheduler Service`, рабочий каталог — каталог, в котором найдены `.env`/`settings.xml` (обычно каталог `scheduler.exe`). Учётная запись по умолчанию — `LocalSystem`: у неё свой `PATH` и нет сетевых дисков пользователя; в `shell`-задачах указывайте полные пути. При необходимости смените учётную запись в `services.msc`.

Остановка службы (`service_stop.bat` / `sc stop "Scheduler Service"`) инициирует тот же graceful-stop, что и `Ctrl+C`; менеджер служб ждёт до 35 с.

Запуск `scheduler.exe` из консоли при `APP_BIN=service` работает как обычный интерактивный процесс.

---

## 6. Docker

В репозитории есть только `compose.yaml` с PostgreSQL для разработки:

```bash
docker compose up -d        # поднимет scheduler-postgres на ${DB_PORT}, БД ${DB_NAME}
docker compose down -v      # удалить вместе с данными
```

Compose подставляет `DB_*` из `.env` в корне проекта.

Dockerfile для самого приложения в репозитории **отсутствует**. Если нужен контейнер — пример multi-stage сборки:

```dockerfile
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/scheduler ./cmd/schedulerapp

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata bash
WORKDIR /app
COPY --from=build /out/scheduler /app/scheduler
VOLUME ["/app/logs"]
ENTRYPOINT ["/app/scheduler"]
```

Запуск: все настройки можно передать переменными окружения (файл `.env` не обязателен):

```bash
docker run --rm --env-file .env -e DB_HOST=host.docker.internal -e APP_ALLOW_IP=172.17.0.1 \
  -p 8080:8080 -v $PWD/logs:/app/logs scheduler:local
```

Учтите: внутри контейнера `shell`-задачи выполняются в окружении контейнера (нужные утилиты надо добавить в образ), а `APP_ALLOW_IP` увидит IP docker-сети, а не хоста. Миграции выполняются снаружи (`goose`), т.к. в бинарник они не встроены.

---

## 7. Миграции

Миграции — `migrations/*.sql` в формате goose. Применение:

```bash
make migrate
# эквивалент:
goose -dir migrations postgres "host=$DB_HOST user=$DB_USER password=$DB_PASSWORD dbname=$DB_NAME port=$DB_PORT sslmode=disable" up
```

Полезные команды goose с той же строкой подключения: `status`, `down`, `redo`, `version`.

База `DB_NAME` должна существовать заранее:

```sql
CREATE DATABASE scheduler;
```

Текущая единственная миграция `20260804172809_create_app_table.sql` создаёт `task_statuses`, `tasks`, индексы и **вставляет тестовые задачи** (`test-bash-echo`, `test-failing-cmd`, `test-stale-lock` и др.). На продовой базе после `make migrate` их нужно удалить или выключить:

```bash
# через API
for id in $(curl -sS -H "X-PRIVATE-TOKEN: $APP_KEY" "http://127.0.0.1:8080/api/v1/tasks?fields=id,name" | jq -r '.data.items[] | select(.name|startswith("test-")) | .id'); do
  curl -sS -X DELETE -H "X-PRIVATE-TOKEN: $APP_KEY" http://127.0.0.1:8080/api/v1/tasks/$id
done
```

```sql
-- или SQL
DELETE FROM tasks WHERE name LIKE 'test-%';
```

Известная проблема: таблица `tasks` в этой миграции **не имеет уникального ограничения на `name`**, а код создания задачи использует `INSERT … ON CONFLICT (name)`. Без ограничения PostgreSQL отвергает такой `INSERT`, и `POST /tasks` отвечает `500`. Если это воспроизводится, добавьте ограничение (лучше отдельной миграцией):

```sql
CREATE UNIQUE INDEX IF NOT EXISTS idx_tasks_name ON tasks (name);
```

Подробнее — [REFACTORING.md](REFACTORING.md), раздел «Критические дефекты».

---

## 8. Обновление версии

1. Собрать новую версию: `make build-dist VERSION=x.y.z`.
2. Остановить службу (`systemctl stop scheduler` / `service_stop.bat`). Дождаться завершения — текущие задачи будут прерваны и помечены `FAILED`, если не успеют за время остановки.
3. Заменить бинарник, **не затирая** `.env` (в `dist/` лежит копия настроек со стенда сборки).
4. Применить миграции: `make migrate` (или `goose … up` с нужной строкой подключения).
5. Запустить службу, проверить `GET /api/v1/tasks` и runtime-лог.

Откат: предыдущий бинарник + `goose … down` при необходимости (миграция `Down` удаляет таблицы целиком — делайте бэкап).

---

## 9. Эксплуатация

### Логи

- Каталог `LOGGER_PATH`, файлы `YYYY-MM-DD_HH-MM-SS_<APP_NAME>_<pid>_api.log` и `…_runtime.log`.
- Новый файл — при каждом запуске, при смене даты и при превышении `LOGGER_MAX_SIZE_MB`.
- **Старые файлы не удаляются.** Настройте очистку снаружи, например:

```bash
# /etc/cron.daily/scheduler-logs
find /opt/scheduler/logs -name '*.log' -mtime +14 -delete
```

`logrotate` не требуется: приложение само открывает новые файлы, нужно только удаление старых по возрасту.

### Бэкап

Данные — только таблицы `tasks` и `task_statuses`: `pg_dump -t tasks -t task_statuses`. Логи — по желанию.

### Мониторинг

Health-endpoint пока нет (CHECKLIST #8). Варианты проверки живости:

- `GET /api/v1/tasks?limit=1` с токеном → `200` означает, что HTTP-слой и БД работают.
- SQL: задачи, у которых `next_run_at` сильно в прошлом при `enabled = TRUE` и статусе не `RUNNING`, — признак того, что планировщик не работает:

```sql
SELECT id, name, status_id, to_timestamp(next_run_at) AS next_run_at
FROM tasks
WHERE enabled AND status_id <> 2 AND next_run_at < EXTRACT(EPOCH FROM NOW()) - 300;
```

- Упавшие задачи: `GET /api/v1/tasks?status=FAILED&fields=id,name,lastError`.

### Ресурсы

- Параллельность = `APP_WORKER_LIMIT`. Каждая `shell`-задача — отдельный процесс; подбирайте под CPU/память хоста.
- Соединений к БД — до `max(4, CPU)`; SQL-операции короткие, нагрузка на БД минимальная.

---

## 10. Диагностика

| Симптом | Причина | Что делать |
|---|---|---|
| При старте `APP_SYNC_LOOP is required` / `APP_WORKER_LIMIT must be > 0` / `DB_* is required` | не задана обязательная переменная | см. [CONFIGURATION.md](CONFIGURATION.md) §2 |
| `failed to initialize postgres connection pool: ping pgxpool: …` | БД недоступна / неверные реквизиты | проверить `DB_*`, доступность порта, `pg_hba.conf` |
| Все запросы `401 private token is not configured` | `APP_KEY` пуст в окружении, `.env` и `settings.xml` | записать ключ в `.env` (`make key-generate-env`) или в непустой `<APP_KEY>` |
| `401 invalid private token` | токен в заголовке не совпал | заголовок именно `X-PRIVATE-TOKEN`; проверить пробелы/кавычки |
| `403 ip is not allowed` | клиент пришёл с другого IP (например `::1` вместо `127.0.0.1`, или IP прокси) | добавить адрес в `APP_ALLOW_IP`; смотреть `addr` в api-логе |
| `POST /tasks` → `500`, в api-логе `there is no unique or exclusion constraint matching the ON CONFLICT specification` | нет уникального индекса на `tasks.name` | см. §7 |
| Задача в БД, но не выполняется | `enabled=false`; статус `RUNNING` с чужим `locked_by`; `next_run_at` дальше, чем `now + APP_SYNC_LOOP`; `type` без исполнителя | `GET /tasks/{id}`; подождать `APP_LOCK_TIMEOUT`; `POST /run`; смотреть runtime-лог `task was not claimed` / `failed to get handler` |
| Задача выполняется дважды подряд | `APP_LOCK_TIMEOUT` меньше времени выполнения — `SyncLoop` снял блокировку с работающей задачи | увеличить `APP_LOCK_TIMEOUT` или уменьшить `timeout_seconds` |
| После рестарта задача «висит» в `RUNNING` | процесс упал во время выполнения, блокировка осталась | вернётся в `PENDING` через `APP_LOCK_TIMEOUT`. Быстрее — только SQL: `UPDATE tasks SET status_id = 1, locked_by = NULL, locked_at = NULL WHERE id = …` (`POST /run` не поможет: claim требует `locked_by IS NULL`) |
| `lastError: exit error: signal: killed` | таймаут `timeout_seconds` или остановка процесса | увеличить таймаут; смотреть время в runtime-логе |
| `lastError: exit error: exec: "x": executable file not found in $PATH` | под службой другой `PATH` | полный путь к исполняемому файлу |
| Вывод shell-задачи не виден | он только в runtime-логе | `grep "shell task output" logs/*_runtime.log` |
| `observer stopped, dropping event` в логе | событие пришло после остановки Observer — обычно при форсированном выходе | штатно не возникает; при повторении проверить порядок остановки |
| Неудобно читать логи в консоли Windows при `Makefile.bat run` | формат `inline` рассчитан на файлы (CRLF, одна строка) | для консольного запуска `LOGGER_FORMAT=console` |

Для расследования конкретного запроса возьмите `X-Request-ID` из ответа и найдите его в `*_api.log`; ошибки выполнения задач ищите по `task_id` в `*_runtime.log`.
