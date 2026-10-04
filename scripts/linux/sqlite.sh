#!/bin/bash

set -e

PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
ENV_FILE="$PROJECT_ROOT/.env"

if [ ! -f "$ENV_FILE" ]; then
    echo ".env not exits in $PROJECT_ROOT"
    exit 1
fi

set -a
source "$ENV_FILE"
set +a

if [ -z "$DB_NAME" ]; then
    echo "DB_NAME not exits in .env"
    exit 1
fi

STORAGE_DIR="$PROJECT_ROOT/storage"
mkdir -p "$STORAGE_DIR"

DB_PATH="$STORAGE_DIR/${DB_NAME}.db"
sqlite3 "$DB_PATH" "VACUUM;"

echo "SQLite create: $DB_PATH"
