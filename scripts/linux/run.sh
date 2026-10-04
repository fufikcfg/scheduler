#!/bin/bash

set -e

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"

echo "Running $PROJECT_ROOT/cmd/schedulerapp/main.go"

if [ -f "$PROJECT_ROOT/.env" ]; then
    set -a
    # shellcheck disable=SC1091
    source "$PROJECT_ROOT/.env"
    set +a
fi

export LOGGER_PATH="${PROJECT_ROOT}/out/runtime"
cd "$PROJECT_ROOT"
go mod tidy
go run "$PROJECT_ROOT/cmd/schedulerapp/main.go"
