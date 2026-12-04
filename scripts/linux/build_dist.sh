#!/bin/bash

set -e

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
VERSION="$("$PROJECT_ROOT/scripts/linux/version.sh" "${1:-}")"
STORAGE_SELECT="${2:-${STORAGE:-}}"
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

rm -f "$OUT_DIR/.env" "$OUT_DIR/settings.xml"
if [ -f "$ENV_SRC" ]; then
    cp "$ENV_SRC" "$OUT_DIR/.env"
    echo "Copied $OUT_DIR/.env"
fi
if [ -f "$XML_SRC" ]; then
    cp "$XML_SRC" "$OUT_DIR/settings.xml"
    echo "Copied $OUT_DIR/settings.xml"
fi

# Повторная сборка не должна оставлять файлы от прежнего STORAGE-набора.
rm -rf "$OUT_DIR/storage"
if [ -z "$STORAGE_SELECT" ]; then
    echo "Storage copy skipped (STORAGE is not set)"
elif [ "$STORAGE_SELECT" = "all" ]; then
    cp -R "$PROJECT_ROOT/storage" "$OUT_DIR/storage"
    echo "Copied $OUT_DIR/storage"
else
    IFS=',' read -r -a STORAGE_DIRS <<< "$STORAGE_SELECT"
    for dir in "${STORAGE_DIRS[@]}"; do
        while [[ "$dir" == */ ]]; do
            dir="${dir%/}"
        done
        if [[ -z "$dir" || "$dir" == "." || "$dir" == /* || "$dir" == *\\* \
            || "$dir" =~ ^[[:alpha:]]: || "/$dir/" == *"/../"* || "/$dir/" == *"/./"* ]]; then
            echo "Invalid storage subdirectory: '$dir' (expected relative paths like scripts/py)" >&2
            exit 1
        fi
        if [ ! -d "$PROJECT_ROOT/storage/$dir" ]; then
            echo "Storage subdirectory not found: $PROJECT_ROOT/storage/$dir" >&2
            exit 1
        fi

        mkdir -p "$(dirname "$OUT_DIR/storage/$dir")"
        rm -rf "$OUT_DIR/storage/$dir"
        cp -R "$PROJECT_ROOT/storage/$dir" "$OUT_DIR/storage/$dir"
        echo "Copied storage subdirectory: $dir"
    done
fi

echo "Built $OUT_BIN (mode: $APP_BIN, version: $VERSION)"
