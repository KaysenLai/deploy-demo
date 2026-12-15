#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.11 + gunicorn（SQLite，Flask-Mail 抑制发送）
set -euo pipefail
cd "$(dirname "$0")"

PORT="${PORT:-8117}"
export PORT
export SECRET_KEY="${SECRET_KEY:-local-dev-secret-not-for-production}"
export APP_SETTINGS="${APP_SETTINGS:-config.ProductionConfig}"
export FLASK_DEBUG="${FLASK_DEBUG:-false}"
export DATABASE_URL="${DATABASE_URL:-sqlite:///$PWD/app.db}"
export MAIL_SUPPRESS_SEND="${MAIL_SUPPRESS_SEND:-true}"
export MAIL_SEND_ASYNC="${MAIL_SEND_ASYNC:-false}"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.11"
  uv venv --python 3.11 .venv
fi

echo "[run-local] syncing dependencies from uv.lock"
uv sync --python .venv/bin/python --locked

# 应用数据库迁移（SQLite，幂等）
echo "[run-local] applying database migrations to ${DATABASE_URL}"
.venv/bin/flask --app project:app db upgrade

echo "[run-local] starting gunicorn on 0.0.0.0:${PORT}"
exec .venv/bin/gunicorn \
  --bind "0.0.0.0:${PORT}" \
  --workers "${WEB_CONCURRENCY:-1}" \
  --access-logfile - \
  project:app
