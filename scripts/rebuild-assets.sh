#!/usr/bin/env bash

set -euo pipefail

SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(cd -- "$SCRIPT_DIR/.." && pwd)"

if ! command -v npm >/dev/null 2>&1; then
  echo "npm is required to rebuild Iridium's frontend assets." >&2
  exit 1
fi

if [[ ! -d "$PROJECT_DIR/node_modules" ]]; then
  echo "Dependencies are missing. Run 'npm install' in $PROJECT_DIR first." >&2
  exit 1
fi

cd "$PROJECT_DIR"

echo "Rebuilding Iridium JavaScript and CSS assets..."
npm run build

echo "Assets rebuilt in static/assets."
echo "Rebuild or restart the consuming Go application to load the embedded files."
