#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.12 + SQLite(aiosqlite) + uvicorn
# 仅启动 backend API；cli/ 与生产用的 PostgreSQL/Redis/Memcached/Taskiq/RabbitMQ/SMTP 不参与本地验证。
set -euo pipefail
cd "$(dirname "$0")/backend"

PORT="${PORT:-8114}"
HOST="${HOST:-0.0.0.0}"

# 本地 SQLite 与占位配置（非真实密钥）
export ENVIRONMENT="${ENVIRONMENT:-local}"
export DATABASE_URL="${DATABASE_URL:-sqlite+aiosqlite:///./local-dev.db}"
export CREATE_TABLES_ON_STARTUP="${CREATE_TABLES_ON_STARTUP:-true}"
# 禁用缓存、改用进程内限流/会话，避免连接 Redis / Memcached
export CACHE_ENABLED="${CACHE_ENABLED:-false}"
export RATE_LIMITER_ENABLED="${RATE_LIMITER_ENABLED:-true}"
export RATE_LIMITER_BACKEND="${RATE_LIMITER_BACKEND:-memory}"
export SESSION_BACKEND="${SESSION_BACKEND:-memory}"
export CSRF_ENABLED="${CSRF_ENABLED:-false}"
export SESSION_SECURE_COOKIES="${SESSION_SECURE_COOKIES:-false}"
# 邮件仅写控制台；禁用 Taskiq 消息队列（不连接 Redis / RabbitMQ）
export EMAIL_BACKEND="${EMAIL_BACKEND:-console}"
export TASKIQ_ENABLED="${TASKIQ_ENABLED:-false}"
export SECRET_KEY="${SECRET_KEY:-local-dev-secret-key-not-for-production-0123456789abcdef}"
# SQLAdmin 面板与首个超级用户（本地占位凭据）
export ADMIN_ENABLED="${ADMIN_ENABLED:-true}"
export ADMIN_NAME="${ADMIN_NAME:-Admin User}"
export ADMIN_EMAIL="${ADMIN_EMAIL:-admin@example.com}"
export ADMIN_USERNAME="${ADMIN_USERNAME:-admin}"
export ADMIN_PASSWORD="${ADMIN_PASSWORD:-Change-Me-Now-1!}"
# SQLite 连接池参数（本地小一点即可）
export POSTGRES_POOL_SIZE="${POSTGRES_POOL_SIZE:-5}"
export POSTGRES_MAX_OVERFLOW="${POSTGRES_MAX_OVERFLOW:-0}"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.12"
  uv venv --python 3.12 .venv
fi

echo "[run-local] installing lock-pinned requirements (uv.lock, no dev)"
REQ_FILE="$(mktemp "${TMPDIR:-/tmp}/fastapi-boilerplate-req.XXXXXX")"
trap 'rm -f "$REQ_FILE"' EXIT
uv export --frozen --package fastapi-boilerplate --no-dev --no-editable --no-emit-project --no-hashes -o "$REQ_FILE" >/dev/null
uv pip install --python .venv/bin/python -r "$REQ_FILE"

echo "[run-local] creating tables and seeding initial data (sqlite)"
PYTHONPATH="$PWD:$PWD/src" .venv/bin/python -m scripts.setup_initial_data

echo "[run-local] starting uvicorn on ${HOST}:${PORT}"
exec env PYTHONPATH="$PWD:$PWD/src" .venv/bin/python -m uvicorn src.interfaces.main:app --host "$HOST" --port "$PORT"
