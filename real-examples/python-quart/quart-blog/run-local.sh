#!/usr/bin/env bash
# Local runner for the Quart blog example (in-memory, zero external deps).
# Creates a Python 3.12 virtualenv with uv, installs dependencies and serves the
# ASGI app with Hypercorn. No database initialization or DB env is required.
set -euo pipefail

cd "$(dirname "$0")"

PORT="${PORT:-8106}"
HOST="${HOST:-0.0.0.0}"

if ! command -v uv >/dev/null 2>&1; then
  echo "uv is required: https://docs.astral.sh/uv/" >&2
  exit 1
fi

if [ ! -x .venv/bin/python ]; then
  uv venv --python 3.12 .venv
fi
uv pip install --python .venv/bin/python -r requirements.txt

echo "Starting Quart app on ${HOST}:${PORT}"
PYTHONPATH=src exec .venv/bin/hypercorn --bind "${HOST}:${PORT}" blog:app
