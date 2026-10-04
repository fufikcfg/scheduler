#!/bin/bash

set -e

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
ENV_FILE="$PROJECT_ROOT/.env"

generate_key() {
    openssl rand -hex 32
}

NEW_KEY="$(generate_key)"

if [ ! -f "$ENV_FILE" ]; then
    touch "$ENV_FILE"
fi

if grep -q '^APP_KEY=' "$ENV_FILE"; then
    sed -i "s|^APP_KEY=.*|APP_KEY=${NEW_KEY}|" "$ENV_FILE"
else
    if [ -s "$ENV_FILE" ] && [ -n "$(tail -c 1 "$ENV_FILE")" ]; then
        echo >> "$ENV_FILE"
    fi

    echo "APP_KEY=${NEW_KEY}" >> "$ENV_FILE"
fi

echo "APP_KEY updated in $ENV_FILE"
