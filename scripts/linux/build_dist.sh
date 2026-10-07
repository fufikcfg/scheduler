#!/bin/bash

set -e

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
VERSION="${1:-}"
ENV_SRC="$PROJECT_ROOT/.env"

if [ -z "$VERSION" ]; then
    echo "Usage: build_dist.sh <version>"
    exit 1
fi

if [ ! -f "$ENV_SRC" ]; then
    echo ".env not found in $PROJECT_ROOT. Run: make env"
    exit 1
fi

# shellcheck disable=SC1090
set -a
source "$ENV_SRC"
set +a

if [ "${APP_BIN:-}" != "service" ] && [ "${APP_BIN:-}" != "binary" ]; then
    echo "APP_BIN must be \"service\" or \"binary\", got: \"${APP_BIN:-}\""
    exit 1
fi

OUT_DIR="$PROJECT_ROOT/dist/$VERSION"
OUT_BIN="$OUT_DIR/scheduler"

mkdir -p "$OUT_DIR"
cd "$PROJECT_ROOT"

if [ "$APP_BIN" = "service" ]; then
    go build -tags service -o "$OUT_BIN" "$PROJECT_ROOT/cmd/schedulerapp"
else
    go build -o "$OUT_BIN" "$PROJECT_ROOT/cmd/schedulerapp"
fi

cp "$ENV_SRC" "$OUT_DIR/.env"

echo "Built $OUT_BIN (mode: $APP_BIN)"
echo "Copied $OUT_DIR/.env"
