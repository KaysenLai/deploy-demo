#!/usr/bin/env bash
set -euo pipefail

# Run MDN django-locallibrary-tutorial locally without Docker.
# Idempotent: creates the virtualenv on first run, installs requirements,
# applies migrations, collects static files, seeds demo data once, then serves.

cd "$(dirname "$0")"

PORT="${PORT:-8118}"
PYTHON_VERSION="${PYTHON_VERSION:-3.13}"
export PYTHONDONTWRITEBYTECODE=1
export DJANGO_DEBUG="${DJANGO_DEBUG:-True}"
export DJANGO_SECRET_KEY="${DJANGO_SECRET_KEY:-local-dev-only-not-a-real-secret}"
export DATABASE_URL="${DATABASE_URL:-sqlite:///$(pwd)/db.sqlite3}"

if [ ! -x .venv/bin/python ]; then
  uv venv --python "$PYTHON_VERSION" .venv
fi

uv pip install --python .venv/bin/python --quiet -r requirements.txt

.venv/bin/python manage.py migrate --noinput
.venv/bin/python manage.py collectstatic --noinput >/dev/null

# Idempotent demo seed so the pages have some content.
.venv/bin/python manage.py shell -c "
from catalog.models import Author, Book, BookInstance, Genre, Language
if not Book.objects.exists():
    sf = Genre.objects.get_or_create(name='Science Fiction')[0]
    poetry = Genre.objects.get_or_create(name='Poetry')[0]
    en = Language.objects.get_or_create(name='English')[0]
    fr = Language.objects.get_or_create(name='French')[0]
    a1 = Author.objects.get_or_create(first_name='H. G.', last_name='Wells')[0]
    a2 = Author.objects.get_or_create(first_name='Victor', last_name='Hugo')[0]
    b1 = Book.objects.create(title='The Time Machine', author=a1, language=en,
                             isbn='9780141439976', summary='A time traveller visits the year 802701.')
    b1.genre.set([sf])
    b2 = Book.objects.create(title='Les Miserables', author=a2, language=fr,
                             isbn='9780451419439', summary='A classic French historical novel.')
    b2.genre.set([poetry])
    BookInstance.objects.create(book=b1, imprint='Penguin Classics', status='a')
    BookInstance.objects.create(book=b2, imprint='Signet Classics', status='o')
    print('seeded demo catalog data')
"

echo "Starting django-locallibrary-tutorial on http://127.0.0.1:${PORT}/ (python ${PYTHON_VERSION})"
exec .venv/bin/python manage.py runserver "0.0.0.0:${PORT}" --noreload
