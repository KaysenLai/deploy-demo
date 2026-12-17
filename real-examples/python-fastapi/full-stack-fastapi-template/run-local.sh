#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.12 + uvicorn（无数据库、无 SMTP、无外部服务依赖）
# 只启动后端 API；前端（frontend/，React）不参与本地验证。
set -euo pipefail
cd "$(dirname "$0")/backend"

PORT="${PORT:-8101}"
HOST="${HOST:-0.0.0.0}"

# 仅保留本地开发环境标识与占位密钥；其余配置使用 app/core/config.py 内置本地默认值
export FASTAPI_ENV="${FASTAPI_ENV:-development}"
export SECRET_KEY="${SECRET_KEY:-local-dev-secret-key-not-for-production}"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.12"
  uv venv --python 3.12 .venv
fi

echo "[run-local] installing backend requirements"
uv pip install --python .venv/bin/python -e .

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
