#!/bin/bash
set -e
PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cp "$PROJECT_ROOT/settings/.env.example" "$PROJECT_ROOT/.env"
echo ".env copied from settings/.env.example"
