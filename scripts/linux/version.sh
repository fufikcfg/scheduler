#!/usr/bin/env bash
# Печатает версию, которую нужно вшить в бинарник (cli.Version через -ldflags -X).
# Приоритет:
#   1) аргумент скрипта или переменная окружения VERSION;
#   2) первая версия из CHANGELOG.md (Keep a Changelog: "## [1.2.3]");
#   3) первая semver-подобная строка из changelog.txt (текущий формат);
#   4) "snapshot".

set -euo pipefail

ROOT="$(cd "$(dirname "$0")/../.." && pwd)"

v="${1:-${VERSION:-}}"

if [[ -z "$v" && -f "$ROOT/CHANGELOG.md" ]]; then
    v="$(grep -m1 -E '^## \[[0-9]+\.[0-9]+\.[0-9]+' "$ROOT/CHANGELOG.md" \
        | sed -E 's/^## \[([^]]+)\].*/\1/' || true)"
fi

if [[ -z "$v" && -f "$ROOT/changelog.txt" ]]; then
    v="$(grep -m1 -E '^[0-9]+\.[0-9]+\.[0-9]+([-+][0-9A-Za-z.-]+)?[[:space:]]*$' "$ROOT/changelog.txt" || true)"
    v="${v%$'\r'}"
fi

if [[ -z "$v" ]]; then
    v="snapshot"
fi

printf '%s\n' "$v"
