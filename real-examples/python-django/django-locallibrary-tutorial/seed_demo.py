import os

import django

os.environ.setdefault("DJANGO_SETTINGS_MODULE", "locallibrary.settings")
django.setup()

from catalog.models import Author, Book, BookInstance, Genre, Language  # noqa: E402

if not Book.objects.exists():
    sf = Genre.objects.get_or_create(name="Science Fiction")[0]
    poetry = Genre.objects.get_or_create(name="Poetry")[0]
    en = Language.objects.get_or_create(name="English")[0]
    fr = Language.objects.get_or_create(name="French")[0]
    a1 = Author.objects.get_or_create(first_name="H. G.", last_name="Wells")[0]
    a2 = Author.objects.get_or_create(first_name="Victor", last_name="Hugo")[0]
    b1 = Book.objects.create(
        title="The Time Machine",
        author=a1,
        language=en,
        isbn="9780141439976",
        summary="A time traveller visits the year 802701.",
    )
    b1.genre.set([sf])
    b2 = Book.objects.create(
        title="Les Miserables",
        author=a2,
        language=fr,
        isbn="9780451419439",
        summary="A classic French historical novel.",
    )
    b2.genre.set([poetry])
    BookInstance.objects.create(book=b1, imprint="Penguin Classics", status="a")
    BookInstance.objects.create(book=b2, imprint="Signet Classics", status="o")
    print("seeded demo catalog data")
