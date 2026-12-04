# Changelog

Все заметные изменения в проекте **SchedulerApp** документируются в этом файле.

Формат основан на [Keep a Changelog](https://keepachangelog.com/ru/1.1.0/),
проект придерживается [Семантического Версионирования](https://semver.org/lang/ru/).

Типы изменений: `Added` — новые возможности, `Changed` — изменения существующего
поведения, `Deprecated` — помечено к удалению, `Removed` — удалено, `Fixed` — исправления,
`Security` — уязвимости.

## [Unreleased]

### Added

- Команды миграций `down`, `reset`, `refresh`, `status`, `version`, `up-to`, `down-to` и соответствующие цели `make` / `Makefile.bat`.
- Windows-скрипт системных метрик и adhoc-набор `py_tasks_windows` для soak-теста Windows service.

### Changed

- В главную README добавлены команды управления миграциями и применения adhoc-наборов.

## [0.1.0] - 2026-12-03

### Added

- HTTP API управления задачами: CRUD, `enable`/`disable`, запуск вне очереди, история запусков (`task_runs`).
- Исполнители задач `shell` и `http` с политикой ограничений (`APP_EXECUTORS_ALLOWED`).
- Планировщик: очередь по `next_run_at`, блокировки задач с таймаутом, пул воркеров.
- Миграции схемы, встроенные в бинарник (`internal/migrations/`, goose как библиотека), команды `migrate up`, `seed`, `seed:adhoc`.
- CLI-команды `task …` поверх HTTP API.
- Два режима сборки: обычный бинарник и Windows-служба (build tag `service`), установка systemd unit скриптом `daemon_install.sh`.
- OpenAPI-спецификация в `docs/openapi.yaml`.

[Unreleased]: https://github.com/fufikcfg/scheduler/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/fufikcfg/scheduler/releases/tag/v0.1.0
