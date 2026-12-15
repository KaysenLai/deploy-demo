#!/usr/bin/env bash
# 本地启动脚本：uv + CPython 3.13 + uvicorn（无数据库，内存假用户 + JWT）
set -euo pipefail
cd "$(dirname "$0")"

PORT="${PORT:-8115}"
HOST="${HOST:-0.0.0.0}"

# 占位配置（非真实密钥）；pydantic-settings 也可从 .env 读取，这里显式导出以做到无需 .env 即可启动
export API_USERNAME="${API_USERNAME:-ubuntu}"
export API_PASSWORD="${API_PASSWORD:-debian}"
export API_SECRET_KEY="${API_SECRET_KEY:-local-dev-secret-key-not-for-production-0123456789abcdef}"
export API_ALGORITHM="${API_ALGORITHM:-HS256}"
export API_ACCESS_TOKEN_EXPIRE_MINUTES="${API_ACCESS_TOKEN_EXPIRE_MINUTES:-30}"

if [ ! -x .venv/bin/python ]; then
  echo "[run-local] creating venv with CPython 3.13"
  uv venv --python 3.13 .venv
fi

echo "[run-local] installing requirements"
uv pip install --python .venv/bin/python -e .

echo "[run-local] starting uvicorn on ${HOST}:${PORT}"
exec .venv/bin/python -m uvicorn svc.main:app --host "$HOST" --port "$PORT"
