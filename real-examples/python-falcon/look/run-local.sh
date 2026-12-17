#!/usr/bin/env bash
# Local runner for Falcon's examples/look (WSGI).
# Zero external services: no database or cache. Image files are stored on the
# local filesystem under LOOK_STORAGE_PATH (override to /tmp on read-only
# deployments). Creates a Python 3.12 virtualenv with uv, installs
# dependencies, prepares the storage directory and serves the WSGI app with
# Gunicorn.
set -euo pipefail

cd "$(dirname "$0")"

PORT="${PORT:-8120}"
HOST="${HOST:-0.0.0.0}"
export LOOK_STORAGE_PATH="${LOOK_STORAGE_PATH:-$PWD/runtime/look}"

if ! command -v uv >/dev/null 2>&1; then
  echo "uv is required: https://docs.astral.sh/uv/" >&2
  exit 1
fi

if [ ! -x .venv/bin/python ]; then
  uv venv --python 3.12 .venv
fi
uv pip install --python .venv/bin/python -r requirements.txt

mkdir -p "$LOOK_STORAGE_PATH"

echo "Starting Falcon look (WSGI) app on ${HOST}:${PORT}"
echo "Image storage: ${LOOK_STORAGE_PATH}"
exec .venv/bin/gunicorn --bind "${HOST}:${PORT}" 'wsgi:get_app()'
