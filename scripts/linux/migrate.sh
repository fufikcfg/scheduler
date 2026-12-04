#!/usr/bin/env bash
set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cd "$PROJECT_ROOT"

if [[ -f "$PROJECT_ROOT/.env" ]]; then
  set -a
  # shellcheck disable=SC1091
  source "$PROJECT_ROOT/.env"
  set +a
fi

if [[ $# -eq 0 ]]; then
  set -- up
fi

if [[ "${APP_BIN:-binary}" == "service" ]]; then
  go run -tags service "$PROJECT_ROOT/cmd/schedulerapp" migrate "$@"
else
  go run "$PROJECT_ROOT/cmd/schedulerapp" migrate "$@"
fi
