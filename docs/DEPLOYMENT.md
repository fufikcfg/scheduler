# Развёртывание и эксплуатация

Содержание: [Требования](#1-требования) · [Быстрый старт](#2-быстрый-старт-разработка) · [Сборка](#3-сборка) · [Linux](#4-linux-прод) · [Windows-служба](#5-windows-служба) · [Docker](#6-docker) · [Миграции](#7-миграции) · [Обновление](#8-обновление-версии) · [Эксплуатация](#9-эксплуатация) · [Диагностика](#10-диагностика)

---

## 1. Требования

| Компонент | Версия | Зачем |
|---|---|---|
| Go | ≥ 1.26 (см. `go.mod`) | сборка |
| PostgreSQL | 13+ (в `compose.yaml` — 17) | хранилище задач |
| `openssl` | любая | генерация `APP_KEY` (скрипты `key_generate_*`) |
| `python3` | 3.x | только для `make key-generate-xml` (правка `settings.xml`) |
| Docker + Compose | опционально | локальный PostgreSQL и/или контейнер с приложением |

Отдельный CLI `goose` не нужен: миграции встроены в бинарник (`scheduler migrate up`, `scheduler seed`).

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
docker compose up -d           # поднимает только scheduler-postgres (сервис scheduler — под профилем app, см. §6)

# 3. Схема
make migrate                  # scheduler migrate up (встроенный goose); БД из DB_NAME должна существовать

# 4. Запуск
make run                      # go run (режим из APP_BIN)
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
| `make build-dist [VERSION=x.y.z]` | сборка в `dist/x.y.z/`; без `VERSION` версия берётся из changelog (см. §3 «Версия сборки») |

---

## 3. Сборка

Режим задаётся `APP_BIN` в `.env`:

| `APP_BIN` | Команда | Результат |
|---|---|---|
| `binary` | `go build -o bin/scheduler ./cmd/schedulerapp` | обычный бинарник |
| `service` | `go build -tags service -o bin/scheduler ./cmd/schedulerapp` | бинарник с поддержкой Windows-службы |

```bash
make build                         # -> bin/scheduler, существующие корневые конфиги, весь storage
make build-dist VERSION=0.2.0      # -> dist/0.2.0/scheduler и существующие конфиги; без storage
make build-dist                    # версия из CHANGELOG.md (или "snapshot"), без storage
```

### Копирование `storage` в `build-dist`

По умолчанию `build-dist` не копирует `storage`. Состав задаётся параметром `STORAGE`:

```bash
make build-dist VERSION=0.2.0 STORAGE=scripts/py       # один подкаталог
make build-dist VERSION=0.2.0 STORAGE=dir1,dir2/nested # несколько через запятую
make build-dist VERSION=0.2.0 STORAGE=all              # весь storage
```

Windows — третьим аргументом после версии:

```bat
Makefile.bat build-dist 0.2.0 scripts/py
Makefile.bat build-dist 0.2.0 "dir1,dir2/nested"
Makefile.bat build-dist 0.2.0 all
```

Подкаталоги указываются с `/`, относительно корня `storage/`. Абсолютные пути, `..` и несуществующие каталоги запрещены. Перед копированием прежний `dist/<version>/storage` удаляется, чтобы при смене набора в артефакте не оставались старые файлы. Поведение обычной `make build` не меняется: она копирует весь `storage`.

### Версия сборки

Версия вшивается в бинарник через `-ldflags "-X github.com/fufikcfg/scheduler/internal/transport/cli.Version=…"` и доступна командой `scheduler version` (или `scheduler --version`). Скрипты `build` / `build-dist` определяют версию по цепочке приоритетов:

1. явно переданная — аргумент скрипта (`scripts/linux/build_dist.sh 0.2.0`, `Makefile.bat build-dist 0.2.0`) или переменная `VERSION` (`make build-dist VERSION=0.2.0`);
2. первая версия из `CHANGELOG.md` в формате Keep a Changelog (заголовок `## [1.2.3]`);
3. первая semver-подобная строка из текущего `changelog.txt`;
4. `snapshot`, если ничего не найдено.

Каждая сборка в конце печатает вшитую версию. `changelog.txt` планируется перевести в `CHANGELOG.md` (Keep a Changelog) — скрипты уже поддерживают оба файла, переименование ничего не сломает.

Windows-скрипты `build` / `build-dist` перед компиляцией вызывают `go tool goversioninfo`: из корневого `versioninfo.json` и текущей версии создаётся `resource_windows_amd64.syso`, который Go автоматически встраивает в `.exe`. Строковые и числовые поля `FileVersion` / `ProductVersion` заполняются одновременно; ведущий `v` из версии тега в ресурсе удаляется. Сгенерированный `.syso` удаляется сразу после сборки, в том числе при ошибке компиляции.

Перед релизом версию вручную обновляют и в `CHANGELOG.md`, и в числовых и строковых полях `versioninfo.json`. Release workflow сравнивает `StringFileInfo.ProductVersion` с версией тега и останавливается при расхождении.

Релизный workflow ([`.github/workflows/release.yml`](../.github/workflows/release.yml)) при теге `v*` вшивает в артефакты имя тега целиком (например `v0.2.0`).

Скрипты копируют в каталог сборки только существующие в корне `.env` и/или `settings.xml`; недостающий конфиг не создаётся из примера. Если в корне нет ни одного конфига, сборка завершается ошибкой. При повторной сборке в тот же каталог старые `.env` и `settings.xml` сначала удаляются из результата, поэтому после перехода с двух конфигов на один устаревший файл не остаётся. Непустой тег в `settings.xml` применяется только когда этой переменной нет в окружении и в `.env`. Пустой тег не затирает значение. Если оба файла заполнены по-разному, побеждает `.env`.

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

Тот же результат даёт скрипт [`scripts/linux/daemon_install.sh`](../scripts/linux/daemon_install.sh): создаёт пользователя, пишет unit, включает и запускает службу. Имя службы, каталог, пользователь и прочее передаются параметрами (`--help` за подробностями):

```bash
sudo ./scripts/linux/daemon_install.sh --name scheduler --dir /opt/scheduler --user scheduler
./scripts/linux/daemon_install.sh --dry-run   # только показать unit-файл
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

В корне репозитория есть `Dockerfile` (multi-stage: сборка на `golang:1.26-alpine`, рантайм — `alpine` с непривилегированным пользователем) и `compose.yaml` с двумя сервисами: `scheduler-postgres` и `scheduler`.

Только PostgreSQL (сценарий разработки, как раньше):

```bash
docker compose up -d        # поднимет scheduler-postgres на ${DB_PORT}, БД ${DB_NAME}
docker compose down -v      # удалить вместе с данными
```

Приложение в контейнере рядом с PostgreSQL (сервис `scheduler` живёт под профилем `app`, поэтому голый `up` его не трогает):

```bash
docker compose --profile app up -d --build   # собрать образ и поднять оба сервиса
docker compose logs -f scheduler
```

Как это работает:

- Образ собирается из `Dockerfile`; версия в бинарник передаётся build-arg'ом — `SCHEDULER_VERSION` из окружения/`.env` (default `snapshot`).
- При старте контейнера entrypoint сначала выполняет `/app/scheduler migrate up`, затем запускает приложение. Миграции встроены в бинарник, отдельный goose не нужен. Если миграции падают (БД ещё не готова, неверные реквизиты), контейнер перезапускается (`restart: unless-stopped`), пока не получится.
- `depends_on` с `condition: service_healthy` ждёт готовности PostgreSQL (`pg_isready`).
- Конфигурация — только переменные окружения (секция `environment` в `compose.yaml`; значения подставляются из `.env` в корне). Файлы `.env`/`settings.xml` в образ не копируются (см. `.dockerignore`).
- Внутри docker-сети адрес БД — `scheduler-postgres:5432`, а `APP_SERVER_URL` принудительно `0.0.0.0:8080`, иначе API не доступен с хоста. Порт наружу: `${APP_HTTP_PORT:-8080}`.
- **`APP_ALLOW_IP`**: с хоста запросы приходят с IP шлюза docker-сети, а не `127.0.0.1` — добавьте подсеть сети (например `172.16.0.0/12`) или адрес reverse-proxy, иначе получите `403`.
- Логи пишутся в `/app/logs` (anonymous volume). Чтобы видеть их на хосте, добавьте в сервис `volumes: ["./logs:/app/logs"]` (каталог должен быть доступен на запись пользователю контейнера).

Отдельный образ без compose:

```bash
docker build -t scheduler:local --build-arg VERSION=0.2.0 .
docker run --rm --env-file .env -e DB_HOST=host.docker.internal -e APP_SERVER_URL=0.0.0.0:8080 \
  -p 8080:8080 scheduler:local
# миграции отдельной командой тем же образом:
docker run --rm --env-file .env -e DB_HOST=host.docker.internal scheduler:local migrate up
```

Учтите: внутри контейнера `shell`-задачи выполняются в окружении контейнера (нужные утилиты надо добавить в образ; сам исполнитель по умолчанию выключен и включается через `APP_EXECUTORS_ALLOWED`), а `APP_ALLOW_IP` увидит IP docker-сети, а не хоста.

---

## 7. Миграции

Миграции встроены в бинарник (`internal/migrations/*.sql` через `embed`, goose подключён как библиотека) — внешний CLI goose не нужен.

Новая миграция создаётся скриптом — файл `internal/migrations/<timestamp>_<name>.sql` с goose-заготовкой (`-- +goose Up` / `-- +goose Down`), timestamp в UTC:

```bash
make create-migration name=create_name_table   # или: ./scripts/linux/create_migration.sh create_name_table
# Windows: Makefile.bat create-migration create_name_table
```

```bash
make migrate                  # применить все новые миграции; алиас make migrate-up
make migrate-down             # откатить одну последнюю миграцию
make migrate-reset            # откатить все миграции
make migrate-refresh          # reset + up: пересоздать схему заново
make migrate-status           # состояние всех миграций
make migrate-version          # текущая версия схемы
make migrate-up-to version=20260804172809
make migrate-down-to version=20260804172809

# Windows-аналоги:
# Makefile.bat migrate-up / migrate-down / migrate-reset / migrate-refresh
# Makefile.bat migrate-status / migrate-version
# Makefile.bat migrate-up-to 20260804172809
# Makefile.bat migrate-down-to 20260804172809

# Напрямую, режим из APP_BIN:
go run ./cmd/schedulerapp migrate up
# Или уже собранным бинарником:
./bin/scheduler migrate status
```

Подкоманды бинарника: `migrate up|down|reset|refresh|status|version` и `migrate up-to|down-to <version>`. Все они используют миграции из `internal/migrations/` и таблицу версий `goose_db_version`; `up-to`/`down-to` включают указанную версию в диапазон.

**Перед `down`, `down-to`, `reset` и `refresh` сделайте бэкап:** goose Down-миграции могут удалить таблицы и данные. `refresh` пересоздаёт только схему, общий seed и adhoc-наборы автоматически не применяет.

Тестовые данные отделены от схемы (`internal/migrations/seed/`, таблица версий `goose_seed_version`) и накатываются только по явной команде:

```bash
make seed          # ./bin/scheduler seed — тестовые задачи test-bash-echo, test-failing-cmd, test-stale-lock и др.
```

На проде `seed` не запускайте. Schema-миграции тестовых данных не содержат.

Разовые отладочные данные — отдельно от общего seed: `scheduler seed:adhoc <name>` применяет файл `internal/migrations/seed/adhoc/<name>.sql` в одной транзакции. Такие файлы не участвуют ни в schema-миграциях, ни в `scheduler seed`; таблица версий для них не ведётся, поэтому повторное применение безопасно, только если SQL идемпотентен (`INSERT ... ON CONFLICT (name) DO NOTHING`) — за это отвечает сам файл. Имя — только `[a-z0-9_-]+`; команда без имени печатает список доступных файлов.

```bash
make seed-adhoc name=fix_tasks       # или: go run ./cmd/schedulerapp seed:adhoc fix_tasks
make seed-adhoc name=py_tasks        # Linux soak-тест Python-задач
make seed-adhoc name=py_tasks_windows # soak-тест Windows service
# Windows: Makefile.bat seed-adhoc fix_tasks
# Windows: Makefile.bat seed-adhoc py_tasks_windows
```

База `DB_NAME` должна существовать заранее:

```sql
CREATE DATABASE scheduler;
```

Уникальный индекс `idx_tasks_name` на `tasks(name)` создаётся начальной миграцией — `POST /tasks` с повторным именем работает штатно (возвращает существующую задачу), отдельных действий не требуется.

---

## 8. Обновление версии

1. Собрать новую версию: `make build-dist VERSION=x.y.z` (без `VERSION` — возьмётся из changelog, см. §3 «Версия сборки»).
2. Остановить службу (`systemctl stop scheduler` / `service_stop.bat`). Дождаться завершения: выполняющиеся задачи получают grace-период `APP_SHUTDOWN_GRACE`, не успевшие возвращаются в `PENDING` и будут выполнены после старта.
3. Заменить бинарник, **не затирая** `.env` (в `dist/` лежит копия настроек со стенда сборки).
4. Применить миграции: `make migrate` (или `./scheduler migrate up` рядом с бинарником).
5. Запустить службу, проверить `scheduler version`, `GET /api/v1/tasks` и runtime-лог.

Откат: вернуть предыдущий бинарник и при необходимости восстановить БД из бэкапа (встроенные миграции применяются только вперёд, `down` не поддерживается — делайте бэкап перед обновлением).

---

## 9. Эксплуатация

### Логи

- Каталог `LOGGER_PATH`, файлы `YYYY-MM-DD_HH-MM-SS_<APP_NAME>_<pid>_api.log` и `…_runtime.log`.
- Новый файл — при каждом запуске, при смене даты и при превышении `LOGGER_MAX_SIZE_MB`.
- Удержание старых файлов встроено: `LOGGER_MAX_FILES` (сколько последних файлов на поток хранить) и `LOGGER_MAX_AGE_DAYS` (удалять старше N дней) применяются при каждой ротации; `0` — без ограничения. Если нужна внешняя очистка, достаточно cron-строки вида:

```bash
# /etc/cron.daily/scheduler-logs
find /opt/scheduler/logs -name '*.log' -mtime +14 -delete
```

`logrotate` не требуется: приложение само открывает новые файлы.

### Бэкап

Данные — только таблицы `tasks` и `task_statuses`: `pg_dump -t tasks -t task_statuses`. Логи — по желанию.

### Мониторинг

Варианты проверки живости:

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
| Задача в БД, но не выполняется | `enabled=false`; статус `RUNNING` с чужим `locked_by`; `next_run_at` дальше, чем `now + APP_SYNC_LOOP`; `type` без исполнителя | `GET /tasks/{id}`; подождать `APP_LOCK_TIMEOUT`; `POST /run`; смотреть runtime-лог `task was not claimed` / `failed to get handler` |
| Задача выполняется дважды подряд | `APP_LOCK_TIMEOUT` меньше времени выполнения — `SyncLoop` снял блокировку с работающей задачи | увеличить `APP_LOCK_TIMEOUT` или уменьшить `timeout_seconds` |
| После рестарта задача «висит» в `RUNNING` | процесс упал во время выполнения, блокировка осталась | вернётся в `PENDING` через `APP_LOCK_TIMEOUT`. Быстрее — только SQL: `UPDATE tasks SET status_id = 1, locked_by = NULL, locked_at = NULL WHERE id = …` (`POST /run` не поможет: claim требует `locked_by IS NULL`) |
| `lastError: exit error: signal: killed` | таймаут `timeout_seconds` или остановка процесса | увеличить таймаут; смотреть время в runtime-логе |
| `lastError: exit error: exec: "x": executable file not found in $PATH` | под службой другой `PATH` | полный путь к исполняемому файлу |
| Вывод shell-задачи не виден | он только в runtime-логе | `grep "shell task output" logs/*_runtime.log` |
| `observer stopped, dropping event` в логе | событие пришло после остановки Observer — обычно при форсированном выходе | штатно не возникает; при повторении проверить порядок остановки |
| Неудобно читать логи в консоли Windows при `Makefile.bat run` | формат `inline` рассчитан на файлы (CRLF, одна строка) | для консольного запуска `LOGGER_FORMAT=console` |

Для расследования конкретного запроса возьмите `X-Request-ID` из ответа и найдите его в `*_api.log`; ошибки выполнения задач ищите по `task_id` в `*_runtime.log`.
