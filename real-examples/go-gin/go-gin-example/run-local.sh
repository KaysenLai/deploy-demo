#!/usr/bin/env bash
# Local zero-dependency launcher for the eddycjy/go-gin-example sample.
#
# The service now uses in-memory mock models and an in-memory cache:
# no MySQL, SQLite or Redis connection is required or attempted.
set -euo pipefail

cd "$(dirname "$0")"

export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

# HTTP listener: 0.0.0.0:8108 (conf/app.ini [server] HttpPort = 8000 by default)
export PORT="${PORT:-8108}"

mkdir -p runtime/export runtime/upload/images runtime/qrcode runtime/logs

echo "[run-local] GOPROXY=$GOPROXY PORT=$PORT storage=in-memory (no DB/Redis)"

go mod download
exec go run main.go
