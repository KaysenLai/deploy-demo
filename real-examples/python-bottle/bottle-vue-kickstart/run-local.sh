#!/usr/bin/env bash
# Local runner for bottle-vue-kickstart.
# Creates a Python 3.12 virtualenv with uv, installs dependencies and serves
# the Bottle app on 0.0.0.0:$PORT. No database or external service is needed:
# articles live in process memory. The front-end bundle
# (static/css/style.min.css, static/js/script.min.js) is a webpack build
# artifact and is intentionally NOT built here.
set -euo pipefail

cd "$(dirname "$0")"

PORT="${PORT:-8107}"
HOST="${HOST:-0.0.0.0}"

if ! command -v uv >/dev/null 2>&1; then
  echo "uv is required: https://docs.astral.sh/uv/" >&2
  exit 1
fi

if [ ! -x .venv/bin/python ]; then
  uv venv --python 3.12 .venv
fi
uv pip install --python .venv/bin/python -r requirements.txt

echo "Starting Bottle app on ${HOST}:${PORT} (in-memory store, no database)"
exec env HOST="${HOST}" PORT="${PORT}" .venv/bin/python run.py
