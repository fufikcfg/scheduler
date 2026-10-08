#!/bin/bash
set -e

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
ENV_FILE="$PROJECT_ROOT/.env"

if [ ! -f "$ENV_FILE" ]; then
    echo ".env not found. Run: make env"
    exit 1
fi

NEW_KEY="$(openssl rand -hex 32)"

if grep -q '^APP_KEY=' "$ENV_FILE"; then
    sed -i "s|^APP_KEY=.*|APP_KEY=${NEW_KEY}|" "$ENV_FILE"
else
    if [ -s "$ENV_FILE" ] && [ -n "$(tail -c 1 "$ENV_FILE")" ]; then
        echo >> "$ENV_FILE"
    fi
    echo "APP_KEY=${NEW_KEY}" >> "$ENV_FILE"
fi

echo "APP_KEY updated in $ENV_FILE"
