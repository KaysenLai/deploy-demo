#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.12 + uvicorn（无数据库、无 Redis/Memcached、无 Taskiq、无 SMTP）
# 仅启动 backend API；cli/ 与生产外部服务依赖不参与本地验证。
set -euo pipefail
cd "$(dirname "$0")/backend"

PORT="${PORT:-8114}"
HOST="${HOST:-0.0.0.0}"

# 仅保留本地环境标识与占位密钥；其余配置使用代码内置的本地默认值
export ENVIRONMENT="${ENVIRONMENT:-local}"
export SECRET_KEY="${SECRET_KEY:-local-dev-secret-key-not-for-production-0123456789abcdef}"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.12"
  uv venv --python 3.12 .venv
fi

echo "[run-local] installing lock-pinned requirements (uv.lock, no dev)"
REQ_FILE="$(mktemp "${TMPDIR:-/tmp}/fastapi-boilerplate-req.XXXXXX")"
trap 'rm -f "$REQ_FILE"' EXIT
uv export --frozen --package fastapi-boilerplate --no-dev --no-editable --no-emit-project --no-hashes -o "$REQ_FILE" >/dev/null
uv pip install --python .venv/bin/python -r "$REQ_FILE"

echo "[run-local] starting uvicorn on ${HOST}:${PORT}"
exec env PYTHONPATH="$PWD:$PWD/src" .venv/bin/python -m uvicorn src.interfaces.main:app --host "$HOST" --port "$PORT"
