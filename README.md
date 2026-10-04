# scheduler

Планировщик задач. Задачи лежат в базе, sync подхватывает их в очередь, worker выполняет handler по полю `type`.

## Запуск

Linux:

```bash
make env
make key-generate
make sqlite
make migrate
make run
```

## Что нужно:


Windows из корня репозитория:

```bat
Makefile.bat env
Makefile.bat key-generate
Makefile.bat sqlite
Makefile.bat migrate
Makefile.bat run
```

`env` копирует `settings/.env.example` в `.env`. `key-generate` записывает `APP_KEY`. Сервер слушает `APP_SERVER_URL`, по умолчанию `:8080`.

Переменные в `.env`:

| Переменная | Зачем |
|---|---|
| `APP_KEY` | Имя инстанса, им помечается блокировка задачи |
| `APP_SYNC_LOOP` | Как часто сверяться с базой |
| `APP_LOCK_TIMEOUT` | Через сколько снимать зависшую блокировку |
| `APP_WORKER_LIMIT` | Число worker |
| `APP_JOB_BUFFER` | Размер очереди jobs |
| `APP_SERVER_URL` | Адрес HTTP |
| `APP_SERVER_HTTP_TIMEOUT` | Таймаут остановки сервера |
| `DB_FILE` | Файл SQLite |
| `LOGGER_LEVEL` | Уровень логов |

Скрипты лежат в `scripts/linux` и `scripts/win`.

## HTTP API

Префикс: `/api/v1`.

| Метод | Путь | Описание |
|---|---|---|
| `GET` | `/tasks` | Список. Фильтры: `enabled`, `type`, `status` |
| `GET` | `/tasks/{id}` | Одна задача |
| `POST` | `/tasks` | Создать |
| `PUT` | `/tasks/{id}` | Обновить переданные поля |
| `DELETE` | `/tasks/{id}` | Удалить |
| `POST` | `/tasks/{id}/enable` | Включить |
| `POST` | `/tasks/{id}/disable` | Выключить |
| `POST` | `/tasks/{id}/run` | Поставить запуск на сейчас |

Пример создания:

```http
POST /api/v1/tasks
Content-Type: application/json

{
  "name": "echo job",
  "type": "shell",
  "interval_sec": 30,
  "config": {"command": "echo", "args": ["hi"]}
}
```

`name` и `type` обязательны, `interval_sec` не меньше 0. `config` проверяется для типа задачи. Ошибка валидации возвращается с HTTP 400, неизвестный id — с 404.

Типы:

- `shell` — локальная команда: `command`, `args`, `work_dir`, `timeout_seconds`
- `http` — HTTP-запрос. Можно передать `url`, `command` и `params`: уйдёт JSON `{"command":"...","params":...}`

`interval_sec = 0` означает один запуск. После успеха такая задача выключается.
