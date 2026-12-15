#!/usr/bin/env bash
set -euo pipefail

# Run MDN django-locallibrary-tutorial locally without Docker and without any
# database or external service. Idempotent: creates the virtualenv on first
# run, installs requirements, collects static files, then serves.

cd "$(dirname "$0")"

PORT="${PORT:-8118}"
PYTHON_VERSION="${PYTHON_VERSION:-3.13}"
export PYTHONDONTWRITEBYTECODE=1
export DJANGO_DEBUG="${DJANGO_DEBUG:-True}"
export DJANGO_SECRET_KEY="${DJANGO_SECRET_KEY:-local-dev-only-not-a-real-secret}"

if [ ! -x .venv/bin/python ]; then
  uv venv --python "$PYTHON_VERSION" .venv
fi

uv pip install --python .venv/bin/python --quiet -r requirements.txt

.venv/bin/python manage.py collectstatic --noinput >/dev/null

echo "Starting django-locallibrary-tutorial on http://127.0.0.1:${PORT}/ (python ${PYTHON_VERSION})"
exec .venv/bin/python manage.py runserver "0.0.0.0:${PORT}" --noreload
