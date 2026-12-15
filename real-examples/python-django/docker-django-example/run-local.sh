#!/usr/bin/env bash
set -euo pipefail

# Run nickjj/docker-django-example locally without Docker and without any
# database/Redis/Celery/SMTP dependency. Idempotent: creates the virtualenv on
# first run, syncs locked deps, collects static files, then serves.

cd "$(dirname "$0")"

PORT="${PORT:-8119}"
PYTHON_TARGET="${PYTHON_VERSION:-3.13}"

export PYTHONDONTWRITEBYTECODE=1
export SECRET_KEY="${SECRET_KEY:-local-dev-only-not-a-real-secret}"
export DEBUG="${DEBUG:-true}"
export ALLOWED_HOSTS="${ALLOWED_HOSTS:-.localhost,127.0.0.1,[::1]}"
export STATIC_ROOT="${STATIC_ROOT:-$(pwd)/public_collected}"

if [ ! -x .venv/bin/python ]; then
  uv venv --python "$PYTHON_TARGET" .venv
fi
uv sync --frozen --no-install-project --python "$PYTHON_TARGET"

cd src
../.venv/bin/python manage.py collectstatic --noinput >/dev/null

echo "Starting docker-django-example on http://127.0.0.1:${PORT}/"
exec ../.venv/bin/python manage.py runserver "0.0.0.0:${PORT}" --noreload
