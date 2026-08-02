#!/bin/bash

echo "Running $PROJECT_ROOT/cmd/schedulerapp/main.go"
PROJECT_ROOT="$(cd "$(dirname "$0")/.." && pwd)"

export LOGGER_PATH=${PROJECT_ROOT}/out/runtime && \
    go mod tidy && \
    go run "$PROJECT_ROOT/cmd/schedulerapp/main.go"