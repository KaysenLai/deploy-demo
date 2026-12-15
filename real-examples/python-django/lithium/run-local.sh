#!/usr/bin/env bash
# Local launcher for the lithium (formerly djangox) starter.
# Creates a Python 3.12 virtualenv with uv, installs pinned deps, collects
# static files and serves on 0.0.0.0:${PORT}. No database or external service
# (DB/Redis/SMTP/OAuth) is required.
set -euo pipefail

cd "$(dirname "$0")"

PORT="${PORT:-8103}"
PYTHON_VERSION="${PYTHON_VERSION:-3.12}"

if [ ! -x .venv/bin/python ]; then
  uv venv --python "$PYTHON_VERSION" .venv
fi

uv pip install --python .venv/bin/python -r requirements.txt

# whitenoise serves hashed static names, so a manifest has to exist.
.venv/bin/python manage.py collectstatic --noinput --verbosity 0

exec .venv/bin/python manage.py runserver "0.0.0.0:${PORT}" --noreload
