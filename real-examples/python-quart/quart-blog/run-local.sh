#!/usr/bin/env bash
# Local runner for the Quart blog example.
# Creates a Python 3.12 virtualenv with uv, installs dependencies, initialises the
# SQLite database on first run and serves the ASGI app with Hypercorn.
set -euo pipefail

cd "$(dirname "$0")"

PORT="${PORT:-8106}"
HOST="${HOST:-0.0.0.0}"
DB_FILE="src/blog/blog.db"

if ! command -v uv >/dev/null 2>&1; then
  echo "uv is required: https://docs.astral.sh/uv/" >&2
  exit 1
fi

uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python -r requirements.txt

if [ ! -f "${DB_FILE}" ]; then
  echo "Initialising SQLite database at ${DB_FILE}"
  PYTHONPATH=src .venv/bin/python -c "from blog import init_db; init_db()"
fi

echo "Starting Quart app on ${HOST}:${PORT}"
PYTHONPATH=src exec .venv/bin/hypercorn --bind "${HOST}:${PORT}" blog:app
