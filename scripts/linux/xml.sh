#!/bin/bash
set -e
PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
cp "$PROJECT_ROOT/settings/settings.xml.example" "$PROJECT_ROOT/settings.xml"
echo "settings.xml copied from settings/settings.xml.example"
