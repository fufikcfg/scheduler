#!/bin/bash
set -e

PROJECT_ROOT="$(cd "$(dirname "$0")/../.." && pwd)"
XML_FILE="$PROJECT_ROOT/settings.xml"

if [ ! -f "$XML_FILE" ]; then
    echo "settings.xml not found. Run: make xml"
    exit 1
fi

NEW_KEY="$(openssl rand -hex 32)"

python3 - "$XML_FILE" "$NEW_KEY" <<'PY'
import sys
import re
path, key = sys.argv[1], sys.argv[2]
text = open(path, encoding="utf-8").read()
new, n = re.subn(
    r"(<APP_KEY>)(.*?)(</APP_KEY>)",
    r"\1" + key + r"\3",
    text,
    count=1,
    flags=re.S,
)
if n == 0:
    raise SystemExit("APP_KEY node not found")
open(path, "w", encoding="utf-8").write(new)
print("updated", path)
PY

echo "APP_KEY updated in $XML_FILE"
