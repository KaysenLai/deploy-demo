#!/usr/bin/env bash
# Local zero-dependency launcher for the golang-echo-boilerplate sample.
#
# Repositories are in-memory, OIDC discovery is disabled and no database
# connection is opened. Only the HTTP listener and local dev JWT secrets are
# configured.
set -euo pipefail

cd "$(dirname "$0")"

export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

# HTTP listener: 0.0.0.0:8109
export HOST="${HOST:-0.0.0.0}"
export PORT="${PORT:-8109}"

# Development-only JWT secrets (never use these values outside local runs)
export ACCESS_SECRET="${ACCESS_SECRET:-local-access-secret}"
export REFRESH_SECRET="${REFRESH_SECRET:-local-refresh-secret}"

export LOG_LEVEL="${LOG_LEVEL:-INFO}"

echo "[run-local] GOPROXY=$GOPROXY ${HOST}:${PORT} storage=in-memory (no DB, no Redis, no OIDC discovery)"

go mod download
exec go run ./cmd/service
