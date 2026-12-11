#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.12 + SQLite + uvicorn
# 只启动后端 API；前端（frontend/，React）不参与本地验证。
set -euo pipefail
cd "$(dirname "$0")/backend"

PORT="${PORT:-8101}"
HOST="${HOST:-0.0.0.0}"

# 覆盖为本地 SQLite / 本地开发密钥（.env 中也已改好，这里再显式导出一次）
export FASTAPI_ENV="${FASTAPI_ENV:-development}"
export PROJECT_NAME="${PROJECT_NAME:-Full Stack FastAPI Project}"
export DATABASE_URL="${DATABASE_URL:-sqlite:///./local-dev.db}"
export SECRET_KEY="${SECRET_KEY:-local-dev-secret-key-not-for-production}"
export FIRST_SUPERUSER="${FIRST_SUPERUSER:-admin@example.com}"
export FIRST_SUPERUSER_PASSWORD="${FIRST_SUPERUSER_PASSWORD:-localdevpassword}"
export FRONTEND_HOST="${FRONTEND_HOST:-http://localhost:5173}"
# 关闭邮件相关能力
export SMTP_HOST="${SMTP_HOST:-}"
export EMAILS_FROM_EMAIL="${EMAILS_FROM_EMAIL:-}"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.12"
  uv venv --python 3.12 .venv
fi

echo "[run-local] installing backend requirements"
uv pip install --python .venv/bin/python -e .

echo "[run-local] running alembic migrations (sqlite)"
.venv/bin/python -m alembic upgrade head

echo "[run-local] creating initial superuser"
.venv/bin/python app/initial_data.py

# 上游把 React 构建产物放在 app/frontend（Docker 构建时生成），
# 本地不构建前端，这里放一个占位首页，让 GET / 可访问。
mkdir -p app/frontend
if [ ! -f app/frontend/index.html ]; then
  cat > app/frontend/index.html <<'HTML'
<!doctype html>
<html lang="en">
  <head><meta charset="utf-8" /><title>Local placeholder</title></head>
  <body>
    <h1>FastAPI backend is running</h1>
    <p>Frontend was not built locally. Open <a href="/docs">/docs</a> for the API.</p>
  </body>
</html>
HTML
fi

echo "[run-local] starting uvicorn on ${HOST}:${PORT}"
exec .venv/bin/python -m uvicorn app.main:app --host "$HOST" --port "$PORT"
