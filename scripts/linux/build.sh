#!/bin/bash

set -e

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
OUT_DIR="$PROJECT_ROOT/bin"
OUT_BIN="$OUT_DIR/scheduler"
ENV_SRC="$PROJECT_ROOT/.env"
XML_SRC="$PROJECT_ROOT/settings.xml"

if [ ! -f "$ENV_SRC" ] && [ ! -f "$XML_SRC" ]; then
    echo "No settings found. Run: make xml and/or make env"
    exit 1
fi

if [ -f "$ENV_SRC" ]; then
    set -a
    # shellcheck disable=SC1090
    source "$ENV_SRC"
    set +a
fi
if [ -z "${APP_BIN:-}" ] && [ -f "$XML_SRC" ]; then
    APP_BIN="$(sed -n 's:.*<APP_BIN>\([^<]*\)</APP_BIN>.*:\1:p' "$XML_SRC" | head -n 1)"
fi

if [ "${APP_BIN:-}" != "service" ] && [ "${APP_BIN:-}" != "binary" ]; then
    echo "APP_BIN must be \"service\" or \"binary\", got: \"${APP_BIN:-}\""
    exit 1
fi

mkdir -p "$OUT_DIR"
cd "$PROJECT_ROOT"

VERSION="$("$PROJECT_ROOT/scripts/linux/version.sh" "${1:-}")"
LDFLAGS="-X github.com/fufikcfg/scheduler/internal/transport/cli.Version=${VERSION}"

if [ "$APP_BIN" = "service" ]; then
    go build -tags service -ldflags "$LDFLAGS" -o "$OUT_BIN" "$PROJECT_ROOT/cmd/schedulerapp"
else
    go build -ldflags "$LDFLAGS" -o "$OUT_BIN" "$PROJECT_ROOT/cmd/schedulerapp"
fi

rm -f "$OUT_DIR/.env" "$OUT_DIR/settings.xml"
if [ -f "$ENV_SRC" ]; then
    cp "$ENV_SRC" "$OUT_DIR/.env"
    echo "Copied $OUT_DIR/.env"
fi
if [ -f "$XML_SRC" ]; then
    cp "$XML_SRC" "$OUT_DIR/settings.xml"
    echo "Copied $OUT_DIR/settings.xml"
fi
rm -rf "$OUT_DIR/storage"
cp -R "$PROJECT_ROOT/storage" "$OUT_DIR/storage"

echo "Built $OUT_BIN (mode: $APP_BIN, version: $VERSION)"
echo "Copied $OUT_DIR/storage"
