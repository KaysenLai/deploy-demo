#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.13 + gunicorn（无任何数据库/外部服务依赖）
set -euo pipefail
cd "$(dirname "$0")"

PORT="${PORT:-8116}"
export PORT
export SECRET_KEY="${SECRET_KEY:-local-dev-secret-not-for-production}"
export FLASK_DEBUG="${FLASK_DEBUG:-false}"
export WEB_CONCURRENCY="${WEB_CONCURRENCY:-1}"
export WEB_RELOAD="${WEB_RELOAD:-false}"
export PYTHONPATH="$PWD"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.13"
  uv venv --python 3.13 .venv
fi

echo "[run-local] syncing dependencies from uv.lock"
uv sync --python .venv/bin/python --frozen

export PYTHON_VERSION="${PYTHON_VERSION:-$(.venv/bin/python -c 'import platform; print(platform.python_version())')}"

echo "[run-local] starting gunicorn on 0.0.0.0:${PORT}"
exec .venv/bin/gunicorn -c python:config.gunicorn "hello.app:create_app()"
