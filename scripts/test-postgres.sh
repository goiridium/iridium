#!/usr/bin/env bash
# Spin up a Postgres container via docker-compose, run the GORM integration
# tests against it, then tear everything down.
#
# Usage:
#   ./scripts/test-postgres.sh            # run Postgres tests only
#   ./scripts/test-postgres.sh -v         # verbose
#   ./scripts/test-postgres.sh ./core/... # custom package path

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PROJECT_DIR="$(cd "$SCRIPT_DIR/.." && pwd)"
COMPOSE_FILE="$PROJECT_DIR/docker-compose.test.yml"

# Default test target if none provided.
TEST_ARGS=("${@:-./core/driver/gormdriver/...}")
if [ "$#" -eq 0 ]; then
  TEST_ARGS=("./core/driver/gormdriver/...")
fi

cleanup() {
  echo ">>> Tearing down Postgres..."
  docker compose -f "$COMPOSE_FILE" down -v --remove-orphans 2>/dev/null || true
}
trap cleanup EXIT

echo ">>> Starting Postgres..."
docker compose -f "$COMPOSE_FILE" up -d --wait

export TEST_POSTGRES_DSN="host=localhost port=5433 user=iridium password=secret dbname=iridium_test sslmode=disable"

echo ">>> Running tests..."
cd "$PROJECT_DIR"
go test -count=1 "${TEST_ARGS[@]}"

echo ">>> Done."
