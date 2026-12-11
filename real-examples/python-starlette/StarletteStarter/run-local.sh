#!/usr/bin/env bash
# Local launcher for StarletteStarter.
# Creates a Python 3.12 virtualenv with uv, installs deps, prepares a local
# .env (sqlite, no Redis/SMTP/OAuth), builds the SQLite schema and serves on
# 0.0.0.0:${PORT}.
set -euo pipefail

cd "$(dirname "$0")"

PORT="${PORT:-8104}"
PYTHON_VERSION="${PYTHON_VERSION:-3.12}"

if [ ! -x .venv/bin/python ]; then
  uv venv --python "$PYTHON_VERSION" .venv
fi

# Upstream requirements/apps.txt is unpinned and misses a few runtime deps:
#  - aiosqlite: sqlite+aiosqlite driver
#  - bcrypt: passlib.hash.bcrypt is imported by apps/core/base/db.py
#  - httpx: authlib's httpx integration imports it
uv pip install --python .venv/bin/python \
  -r requirements/apps.txt \
  aiosqlite \
  bcrypt \
  httpx

mkdir -p files/logs files/pids media/account

if [ ! -f .env ]; then
  cp .env.local.example .env
fi

# Upstream ships alembic.ini but no revision history; create tables instead.
.venv/bin/python scripts/init_db.py

exec .venv/bin/python -m uvicorn main:application --host 0.0.0.0 --port "$PORT"
