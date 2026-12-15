#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.11 + gunicorn（无数据库/邮件等外部服务依赖）
set -euo pipefail
cd "$(dirname "$0")"

PORT="${PORT:-8117}"
export PORT
export SECRET_KEY="${SECRET_KEY:-local-dev-secret-not-for-production}"
export APP_SETTINGS="${APP_SETTINGS:-config.ProductionConfig}"
export FLASK_DEBUG="${FLASK_DEBUG:-false}"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.11"
  uv venv --python 3.11 .venv
fi

echo "[run-local] syncing dependencies from uv.lock"
uv sync --python .venv/bin/python --locked

echo "[run-local] starting gunicorn on 0.0.0.0:${PORT}"
exec .venv/bin/gunicorn \
  --bind "0.0.0.0:${PORT}" \
  --workers "${WEB_CONCURRENCY:-1}" \
  --access-logfile - \
  project:app
