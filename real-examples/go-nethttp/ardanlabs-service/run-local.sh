#!/usr/bin/env bash
#
# Local, Docker-free, zero-dependency run of the sales service.
#
#   ./run-local.sh
#
# The service uses in-memory stores, mock authentication and a noop tracer:
# no database, auth service, Tempo or other external service is required.
# The HTTP API listens on 0.0.0.0:8110 by default.
set -euo pipefail

cd "$(dirname "$0")"

export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

export SALES_WEB_API_HOST="${SALES_WEB_API_HOST:-0.0.0.0:8110}"
export SALES_WEB_DEBUG_HOST="${SALES_WEB_DEBUG_HOST:-0.0.0.0:8111}"

echo "[1/2] go mod download"
go mod download

echo "[2/2] starting sales service (in-memory, no DB/auth/Tempo) on ${SALES_WEB_API_HOST} (debug ${SALES_WEB_DEBUG_HOST})"
exec go run ./api/services/sales
