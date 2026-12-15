#!/usr/bin/env bash
# Local runner for Falcon's examples/asgilook (ASGI).
# Zero external services: no database or Redis (caching is in-process memory).
# Image files are stored on the local filesystem under ASGI_LOOK_STORAGE_PATH.
# Creates a Python 3.12 virtualenv with uv, installs dependencies, prepares the
# image storage directory and serves the ASGI app with Uvicorn.
set -euo pipefail

cd "$(dirname "$0")"

PORT="${PORT:-8121}"
HOST="${HOST:-0.0.0.0}"
export ASGI_LOOK_STORAGE_PATH="${ASGI_LOOK_STORAGE_PATH:-$PWD/runtime/asgilook}"

if ! command -v uv >/dev/null 2>&1; then
  echo "uv is required: https://docs.astral.sh/uv/" >&2
  exit 1
fi

if [ ! -x .venv/bin/python ]; then
  uv venv --python 3.12 .venv
fi
uv pip install --python .venv/bin/python -r requirements.txt

mkdir -p "$ASGI_LOOK_STORAGE_PATH"

echo "Starting Falcon asgilook (ASGI) app on ${HOST}:${PORT}"
echo "Image storage: ${ASGI_LOOK_STORAGE_PATH} (in-process memory cache, no Redis)"
exec .venv/bin/uvicorn local_asgi:app --host "${HOST}" --port "${PORT}"
