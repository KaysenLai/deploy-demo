#!/usr/bin/env bash
set -euo pipefail

# Run nickjj/docker-django-example locally without Docker.
# PostgreSQL -> SQLite, Redis cache -> LocMemCache, Celery worker not started,
# debug toolbar disabled, static manifest skipped (frontend assets not built).
# Idempotent: creates the virtualenv on first run, syncs locked deps, migrates,
# collects static files, then serves.

cd "$(dirname "$0")"

PORT="${PORT:-8119}"
PYTHON_TARGET="${PYTHON_VERSION:-3.13}"

export PYTHONDONTWRITEBYTECODE=1
export SECRET_KEY="${SECRET_KEY:-local-dev-only-not-a-real-secret}"
export DEBUG="${DEBUG:-true}"
export ENABLE_DEBUG_TOOLBAR="${ENABLE_DEBUG_TOOLBAR:-false}"
export ALLOWED_HOSTS="${ALLOWED_HOSTS:-.localhost,127.0.0.1,[::1]}"
export USE_SQLITE="${USE_SQLITE:-true}"
export SQLITE_DB_PATH="${SQLITE_DB_PATH:-$(pwd)/db.sqlite3}"
export USE_LOCMEM_CACHE="${USE_LOCMEM_CACHE:-true}"
export REDIS_URL="${REDIS_URL:-redis://127.0.0.1:6379/0}"
export STATICFILES_STORAGE_BACKEND="${STATICFILES_STORAGE_BACKEND:-django.contrib.staticfiles.storage.StaticFilesStorage}"
export STATICFILES_DIRS="${STATICFILES_DIRS:-$(pwd)/public}"
export STATIC_ROOT="${STATIC_ROOT:-$(pwd)/public_collected}"

if [ ! -x .venv/bin/python ]; then
  uv venv --python "$PYTHON_TARGET" .venv
fi
uv sync --frozen --no-install-project --python "$PYTHON_TARGET"

# pages.views reads PYTHON_VERSION for display on the home page.
export PYTHON_VERSION="$(.venv/bin/python -c 'import platform; print(platform.python_version())')"

cd src
../.venv/bin/python manage.py migrate --noinput
../.venv/bin/python manage.py collectstatic --noinput >/dev/null

echo "Starting docker-django-example on http://127.0.0.1:${PORT}/ (python ${PYTHON_VERSION})"
exec ../.venv/bin/python manage.py runserver "0.0.0.0:${PORT}" --noreload
