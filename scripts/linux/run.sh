#!/bin/bash

set -e

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"

if [ -f "$PROJECT_ROOT/.env" ]; then
    set -a
    # shellcheck disable=SC1091
    source "$PROJECT_ROOT/.env"
    set +a
fi

export LOGGER_PATH="${PROJECT_ROOT}/out/runtime"
cd "$PROJECT_ROOT"
go mod tidy

if [ "${APP_BIN:-binary}" = "service" ]; then
    echo "Running cmd/schedulerapp (mode: service)"
    go run -tags service "$PROJECT_ROOT/cmd/schedulerapp"
else
    echo "Running cmd/schedulerapp (mode: binary)"
    go run "$PROJECT_ROOT/cmd/schedulerapp"
fi
