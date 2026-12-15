#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.13 + gunicorn（SQLite，禁用 Redis/Celery 连接）
set -euo pipefail
cd "$(dirname "$0")"

PORT="${PORT:-8116}"
export PORT
export SECRET_KEY="${SECRET_KEY:-local-dev-secret-not-for-production}"
export FLASK_DEBUG="${FLASK_DEBUG:-false}"
export WEB_CONCURRENCY="${WEB_CONCURRENCY:-1}"
export WEB_RELOAD="${WEB_RELOAD:-false}"
export DATABASE_URL="${DATABASE_URL:-sqlite:///$PWD/local.sqlite3}"
export PYTHONPATH="$PWD"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.13"
  uv venv --python 3.13 .venv
fi

echo "[run-local] syncing dependencies from uv.lock"
uv sync --python .venv/bin/python --frozen

export PYTHON_VERSION="${PYTHON_VERSION:-$(.venv/bin/python -c 'import platform; print(platform.python_version())')}"

# 初始化 SQLite（上游暂无迁移版本，alembic upgrade head 会建库并记录版本表）
echo "[run-local] running alembic migrations against ${DATABASE_URL}"
PATH="$PWD/.venv/bin:$PATH" .venv/bin/flask --app hello.app:create_app db migrate

echo "[run-local] starting gunicorn on 0.0.0.0:${PORT}"
exec .venv/bin/gunicorn -c python:config.gunicorn "hello.app:create_app()"
