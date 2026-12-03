#!/bin/bash

set -e

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
VERSION="$("$PROJECT_ROOT/scripts/linux/version.sh" "${1:-}")"
ENV_SRC="$PROJECT_ROOT/.env"
XML_SRC="$PROJECT_ROOT/settings.xml"

if [ ! -f "$ENV_SRC" ] && [ ! -f "$XML_SRC" ]; then
    echo "No settings found. Run: make xml and/or make env"
    exit 1
fi
if [ ! -f "$ENV_SRC" ]; then
    cp "$PROJECT_ROOT/settings/.env.example" "$ENV_SRC"
fi
if [ ! -f "$XML_SRC" ]; then
    cp "$PROJECT_ROOT/settings/settings.xml.example" "$XML_SRC"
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

LDFLAGS="-X github.com/fufikcfg/scheduler/internal/transport/cli.Version=${VERSION}"

if [ "$APP_BIN" = "service" ]; then
    go build -tags service -ldflags "$LDFLAGS" -o "$OUT_BIN" "$PROJECT_ROOT/cmd/schedulerapp"
else
    go build -ldflags "$LDFLAGS" -o "$OUT_BIN" "$PROJECT_ROOT/cmd/schedulerapp"
fi

cp "$ENV_SRC" "$OUT_DIR/.env"
cp "$XML_SRC" "$OUT_DIR/settings.xml"

echo "Built $OUT_BIN (mode: $APP_BIN, version: $VERSION)"
echo "Copied $OUT_DIR/.env"
echo "Copied $OUT_DIR/settings.xml"
