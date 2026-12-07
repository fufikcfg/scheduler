# Changelog

Все заметные изменения в проекте **SchedulerApp** документируются в этом файле.

Формат основан на [Keep a Changelog](https://keepachangelog.com/ru/1.1.0/),
проект придерживается [Семантического Версионирования](https://semver.org/lang/ru/).

Типы изменений: `Added` — новые возможности, `Changed` — изменения существующего
поведения, `Deprecated` — помечено к удалению, `Removed` — удалено, `Fixed` — исправления,
`Security` — уязвимости.

## [Unreleased]

## [0.1.1] - 2026-12-07

### Added

- В Windows-бинарники встраиваются `FileVersion`, `ProductVersion`, `ProductName` и другие поля `VERSIONINFO` через `goversioninfo`.

### Changed

- Примеры конфигурации синхронизированы с действующими настройками graceful shutdown и удержания логов.
- Сгенерированный `resource_windows_amd64.syso` удаляется сразу после Windows-сборки.

## [0.1.0] - 2026-12-04

### Added

- HTTP API управления задачами: CRUD, `enable`/`disable`, запуск вне очереди, история запусков (`task_runs`).
- Исполнители задач `shell` и `http` с политикой ограничений (`APP_EXECUTORS_ALLOWED`).
- Планировщик: очередь по `next_run_at`, блокировки задач с таймаутом, пул воркеров.
- Миграции схемы, встроенные в бинарник (`internal/migrations/`, goose как библиотека): команды `migrate up`, `down`, `reset`, `refresh`, `status`, `version`, `up-to`, `down-to`, `seed`, `seed:adhoc` и соответствующие цели `make` / `Makefile.bat`.
- CLI-команды `task …` поверх HTTP API.
- Два режима сборки: обычный бинарник и Windows-служба (build tag `service`), установка systemd unit скриптом `daemon_install.sh`.
- OpenAPI-спецификация в `docs/openapi.yaml`.
- Windows-скрипт системных метрик и adhoc-набор `py_tasks_windows` для soak-теста Windows service.
- Параметр `STORAGE` для `build-dist`: выборочное копирование подкаталогов или всего `storage` через `all`.

### Changed

- В главную README добавлены команды управления миграциями и применения adhoc-наборов.
- `make build` копирует весь `storage`; `build-dist` без `STORAGE` не копирует его.
- Локальные сборки копируют только существующие в корне `.env` и/или `settings.xml`, не создают недостающие конфиги из примеров и удаляют устаревшие конфиги из каталога результата.

### Removed

- Устаревший флаг `APP_ALLOW_SHELL_TASKS`; разрешения исполнителей задаются только через `APP_EXECUTORS_ALLOWED`.

### Fixed

- CLI `task update` использует `PATCH /tasks/{id}` вместо несовместимого с сервером `PUT`.
- Windows service явно переключается в каталог приложения, shell-вывод очищается до валидного UTF-8.
- `heartbeat.py` работает на Windows без `os.getloadavg`; Windows adhoc-задачи запускают Python с `-X utf8`.

[Unreleased]: https://github.com/fufikcfg/scheduler/compare/v0.1.1...HEAD
[0.1.1]: https://github.com/fufikcfg/scheduler/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/fufikcfg/scheduler/releases/tag/v0.1.0
