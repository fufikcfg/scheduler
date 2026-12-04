#!/usr/bin/env bash
# Создаёт файл миграции internal/migrations/<timestamp>_<name>.sql с goose-заготовкой.
#
# Использование:
#   create_migration.sh <name>          (name: a-z, 0-9, _)
#   make create-migration name=create_name_table
#
# Timestamp в UTC, формат совпадает с существующими миграциями (YYYYMMDDHHMMSS).

set -euo pipefail

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
MIGRATIONS_DIR="$PROJECT_ROOT/internal/migrations"

NAME="${1:-}"

if [[ -z "$NAME" ]]; then
    echo "usage: create_migration.sh <name> (example: create_migration.sh create_name_table)" >&2
    exit 2
fi

if [[ ! "$NAME" =~ ^[a-z0-9_]+$ ]]; then
    echo "invalid name: $NAME (allowed: a-z, 0-9, _)" >&2
    exit 2
fi

if compgen -G "$MIGRATIONS_DIR/*_${NAME}.sql" > /dev/null; then
    echo "migration already exists:" >&2
    ls "$MIGRATIONS_DIR"/*_"$NAME".sql >&2
    exit 1
fi

TS="$(date -u +%Y%m%d%H%M%S)"
FILE="$MIGRATIONS_DIR/${TS}_${NAME}.sql"

# goose не принимает две миграции с одной версией: если файл с таким
# timestamp уже есть (создан в ту же секунду под другим именем), ждём следующую.
while compgen -G "$MIGRATIONS_DIR/${TS}_*.sql" > /dev/null; do
    sleep 1
    TS="$(date -u +%Y%m%d%H%M%S)"
    FILE="$MIGRATIONS_DIR/${TS}_${NAME}.sql"
done

cat > "$FILE" <<'EOF'
-- +goose Up


-- +goose Down

EOF

echo "created $FILE"
