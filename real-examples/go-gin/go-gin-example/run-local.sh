#!/usr/bin/env bash
# Local launcher for the eddycjy/go-gin-example sample.
#
# Replaces the upstream MySQL + Redis services with a SQLite file database.
# Redis is optional at runtime: only the tag/article cache uses it, and a
# missing Redis instance degrades to direct database reads.
set -euo pipefail

cd "$(dirname "$0")"

export GOPROXY="${GOPROXY:-https://goproxy.cn,direct}"

# HTTP listener: 0.0.0.0:8108 (conf/app.ini [server] HttpPort = 8000 by default)
export PORT="${PORT:-8108}"

mkdir -p runtime/export runtime/upload/images runtime/qrcode runtime/logs

echo "[run-local] GOPROXY=$GOPROXY PORT=$PORT db=runtime/blog.db"

go mod download
exec go run main.go
