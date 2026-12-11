#!/usr/bin/env bash
# Local launcher for the golang-echo-boilerplate sample.
#
# Replaces the upstream MySQL + Docker Compose setup with a single-file SQLite
# database so the API can be started with nothing but a Go toolchain.
set -euo pipefail

cd "$(dirname "$0")"

export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

# HTTP listener: 0.0.0.0:8109
export HOST="${HOST:-0.0.0.0}"
export PORT="${PORT:-8109}"

# SQLite instead of MySQL (see internal/db/connection.go)
export DB_DRIVER="${DB_DRIVER:-sqlite}"
export DB_NAME="${DB_NAME:-runtime/echo.db}"

# Development-only JWT secrets (never use these values outside local runs)
export ACCESS_SECRET="${ACCESS_SECRET:-local-access-secret}"
export REFRESH_SECRET="${REFRESH_SECRET:-local-refresh-secret}"

# Leave empty to disable the Google OIDC discovery call at startup
export OPEN_ID_CLIENT_ID="${OPEN_ID_CLIENT_ID:-}"

export LOG_LEVEL="${LOG_LEVEL:-INFO}"

mkdir -p "$(dirname "$DB_NAME")"

echo "[run-local] GOPROXY=$GOPROXY DB_DRIVER=$DB_DRIVER DB_NAME=$DB_NAME ${HOST}:${PORT}"

go mod download
exec go run ./cmd/service
