#!/bin/bash
# Alias: use make env
exec "$(cd "$(dirname "$0")" && pwd)/env.sh"
