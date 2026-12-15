"""In-memory catalog data used by read-only views (no database required)."""

from dataclasses import dataclass, field
from datetime import date
from typing import Any, List, Optional


class MockCollection:
    """Small stand-in for a Django related manager / queryset."""

    def __init__(self, items=()):
        self._items = list(items)

    def all(self):
        return self._items

    def count(self):
        return len(self._items)

    def __iter__(self):
        return iter(self._items)

    def __len__(self):
        return len(self._items)

    def __bool__(self):
        return bool(self._items)


@dataclass
class MockGenre:
    id: int
    name: str
    books: list = field(default_factory=list)

    def __str__(self):
        return self.name

    def get_absolute_url(self):
        return f'/catalog/genre/{self.id}'

    @property
    def book_set(self):
        return MockCollection(self.books)


@dataclass
class MockLanguage:
    id: int
    name: str
    books: list = field(default_factory=list)

    def __str__(self):
        return self.name

    def get_absolute_url(self):
        return f'/catalog/language/{self.id}'

    @property
    def book_set(self):
        return MockCollection(self.books)


@dataclass
class MockAuthor:
    id: int
    first_name: str
    last_name: str
    date_of_birth: Optional[date] = None
    date_of_death: Optional[date] = None
    books: list = field(default_factory=list)

    def __str__(self):
        return f'{self.last_name}, {self.first_name}'

    def get_absolute_url(self):
        return f'/catalog/author/{self.id}'

    @property
    def book_set(self):
        return MockCollection(self.books)


@dataclass
class MockBookInstance:
    id: str
    book: Any
    imprint: str
    status: str = 'a'
    due_back: Optional[date] = None
    borrower: Any = None

    class LoanStatus:
        MAINTENANCE = 'm'
        ON_LOAN = 'o'
        AVAILABLE = 'a'
        RESERVED = 'r'

    def get_status_display(self):
        return {
            'm': 'Maintenance',
            'o': 'On loan',
            'a': 'Available',
            'r': 'Reserved',
        }.get(self.status, self.status)

    def get_absolute_url(self):
        return f'/catalog/bookinstance/{self.id}'

    @property
    def pk(self):
        return self.id

    @property
    def is_overdue(self):
        return bool(self.due_back and date.today() > self.due_back)

    def __str__(self):
        return f'{self.id} ({self.book.title})'


@dataclass
class MockBook:
    id: int
    title: str
    author: MockAuthor
    summary: str
    isbn: str
    language: MockLanguage
    genres: List[MockGenre] = field(default_factory=list)
    copies: List[MockBookInstance] = field(default_factory=list)

    def __str__(self):
        return self.title

    def get_absolute_url(self):
        return f'/catalog/book/{self.id}'

    @property
    def pk(self):
        return self.id

    @property
    def genre(self):
        return MockCollection(self.genres)

    @property
    def bookinstance_set(self):
        return MockCollection(self.copies)

    def display_genre(self):
        return ', '.join(genre.name for genre in self.genres[:3])


def _build_catalog():
    sf = MockGenre(id=1, name='Science Fiction')
    poetry = MockGenre(id=2, name='Poetry')
    english = MockLanguage(id=1, name='English')
    french = MockLanguage(id=2, name='French')
    wells = MockAuthor(
        id=1,
        first_name='H. G.',
        last_name='Wells',
        date_of_birth=date(1866, 9, 21),
        date_of_death=date(1946, 8, 13),
    )
    hugo = MockAuthor(
        id=2,
        first_name='Victor',
        last_name='Hugo',
        date_of_birth=date(1802, 2, 26),
        date_of_death=date(1885, 5, 22),
    )
    time_machine = MockBook(
        id=1,
        title='The Time Machine',
        author=wells,
        summary='A time traveller visits the year 802701.',
        isbn='9780141439976',
        language=english,
        genres=[sf],
    )
    miserables = MockBook(
        id=2,
        title='Les Miserables',
        author=hugo,
        summary='A classic French historical novel.',
        isbn='9780451419439',
        language=french,
        genres=[poetry],
    )
    sf.books.append(time_machine)
    poetry.books.append(miserables)
    english.books.append(time_machine)
    french.books.append(miserables)
    wells.books.append(time_machine)
    hugo.books.append(miserables)

    instance1 = MockBookInstance(
        id='11111111-1111-1111-1111-111111111111',
        book=time_machine,
        imprint='Penguin Classics',
        status=MockBookInstance.LoanStatus.AVAILABLE,
    )
    instance2 = MockBookInstance(
        id='22222222-2222-2222-2222-222222222222',
        book=miserables,
        imprint='Signet Classics',
        status=MockBookInstance.LoanStatus.ON_LOAN,
    )
    time_machine.copies.append(instance1)
    miserables.copies.append(instance2)

    genres = [sf, poetry]
    languages = [english, french]
    authors = [wells, hugo]
    books = [time_machine, miserables]
    instances = [instance1, instance2]
    return genres, languages, authors, books, instances


GENRES, LANGUAGES, AUTHORS, BOOKS, BOOKINSTANCES = _build_catalog()


def find_by_id(items, pk):
    for item in items:
        if str(item.id) == str(pk):
            return item
    return None
