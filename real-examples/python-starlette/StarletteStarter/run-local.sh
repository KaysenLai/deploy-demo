#!/usr/bin/env bash
# Local launcher for StarletteStarter (offline mode).
# Creates a Python 3.12 virtualenv with uv, installs deps, creates basic runtime
# directories and serves on 0.0.0.0:${PORT}. No database/Redis/SMTP/OAuth
# connection or initialization is required.
set -euo pipefail

cd "$(dirname "$0")"

PORT="${PORT:-8104}"
PYTHON_VERSION="${PYTHON_VERSION:-3.12}"

if [ ! -x .venv/bin/python ]; then
  uv venv --python "$PYTHON_VERSION" .venv
fi

# Upstream requirements/apps.txt is unpinned and misses a few runtime deps:
#  - bcrypt: passlib.hash.bcrypt is imported by apps/core/base/db.py
#  - httpx: authlib's httpx integration imports it
uv pip install --python .venv/bin/python \
  -r requirements/apps.txt \
  bcrypt \
  httpx

mkdir -p files/logs files/pids media/account

if [ ! -f .env ]; then
  cp .env.local.example .env
fi

exec .venv/bin/python -m uvicorn main:application --host 0.0.0.0 --port "$PORT"
