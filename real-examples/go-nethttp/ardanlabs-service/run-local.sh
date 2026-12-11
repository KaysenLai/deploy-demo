#!/usr/bin/env bash
#
# Local, Docker-free run of the sales service on top of SQLite.
#
#   ./run-local.sh
#
# The script downloads the Go modules, creates/seeds the SQLite database and
# starts the HTTP API on 0.0.0.0:8110 (debug/pprof server on 0.0.0.0:8111).
# Everything can be overridden with environment variables.
set -euo pipefail

cd "$(dirname "$0")"

export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

# A ".db" host switches sqldb.Open to the pure Go SQLite driver.
export SALES_DB_HOST="${SALES_DB_HOST:-$PWD/data/service.db}"
export SALES_WEB_API_HOST="${SALES_WEB_API_HOST:-0.0.0.0:8110}"
export SALES_WEB_DEBUG_HOST="${SALES_WEB_DEBUG_HOST:-0.0.0.0:8111}"
export SALES_AUTH_HOST="${SALES_AUTH_HOST:-http://127.0.0.1:6000}"
export SALES_TEMPO_HOST="${SALES_TEMPO_HOST:-localhost:4317}"
export SALES_TEMPO_PROBABILITY="${SALES_TEMPO_PROBABILITY:-0}"

echo "[1/3] go mod download"
go mod download

echo "[2/3] migrating and seeding SQLite database: ${SALES_DB_HOST}"
mkdir -p "$(dirname "${SALES_DB_HOST}")"
go run ./api/tooling/admin migrate-seed

echo "[3/3] starting sales service on ${SALES_WEB_API_HOST} (debug ${SALES_WEB_DEBUG_HOST})"
exec go run ./api/services/sales
