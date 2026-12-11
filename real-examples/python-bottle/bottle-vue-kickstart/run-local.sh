#!/usr/bin/env bash
# Local runner for bottle-vue-kickstart.
# Creates a Python 3.12 virtualenv with uv, installs dependencies, seeds the
# SQLite database on first run and serves the Bottle app on 0.0.0.0:$PORT.
# The front-end bundle (static/css/style.min.css, static/js/script.min.js) is a
# webpack build artifact and is intentionally NOT built here.
set -euo pipefail

cd "$(dirname "$0")"

PORT="${PORT:-8107}"
HOST="${HOST:-0.0.0.0}"

if ! command -v uv >/dev/null 2>&1; then
  echo "uv is required: https://docs.astral.sh/uv/" >&2
  exit 1
fi

uv venv --python 3.12 .venv
uv pip install --python .venv/bin/python -r requirements.txt

if [ ! -f articles.db ]; then
  echo "Seeding SQLite database articles.db"
  .venv/bin/python _devtools/install_init_database.py
fi

echo "Starting Bottle app on ${HOST}:${PORT}"
exec env HOST="${HOST}" PORT="${PORT}" .venv/bin/python run.py
