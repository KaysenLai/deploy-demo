#!/usr/bin/env bash
# Local launcher for the lithium (formerly djangox) starter.
# Creates a Python 3.12 virtualenv with uv, installs pinned deps, applies
# SQLite migrations, collects static files and serves on 0.0.0.0:${PORT}.
set -euo pipefail

cd "$(dirname "$0")"

PORT="${PORT:-8103}"
PYTHON_VERSION="${PYTHON_VERSION:-3.12}"

if [ ! -x .venv/bin/python ]; then
  uv venv --python "$PYTHON_VERSION" .venv
fi

uv pip install --python .venv/bin/python -r requirements.txt

# SQLite database (db.sqlite3) is created by migrate.
.venv/bin/python manage.py migrate --noinput

# whitenoise serves hashed static names, so a manifest has to exist.
.venv/bin/python manage.py collectstatic --noinput --verbosity 0

exec .venv/bin/python manage.py runserver "0.0.0.0:${PORT}" --noreload
