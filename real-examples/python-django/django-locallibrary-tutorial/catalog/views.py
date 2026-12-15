"""Read-only views backed by in-memory mock data instead of a database."""

from django.shortcuts import render

# Create your views here.

from .models import Book, Author, BookInstance, Genre, Language
from .mock_data import (
    AUTHORS,
    BOOKINSTANCES,
    BOOKS,
    GENRES,
    LANGUAGES,
    find_by_id,
)

from django.views import generic


def index(request):
    """View function for home page of site."""
    # Generate counts from in-memory mock data (no database queries).
    num_books = len(BOOKS)
    num_instances = len(BOOKINSTANCES)
    # Available copies of books
    num_instances_available = len([
        instance for instance in BOOKINSTANCES
        if instance.status == BookInstance.LoanStatus.AVAILABLE
    ])
    num_authors = len(AUTHORS)

    # Number of visits to this view, as counted in the session variable.
    num_visits = request.session.get('num_visits', 0)
    num_visits += 1
    request.session['num_visits'] = num_visits

    context = {
        'num_books': num_books,
        'num_instances': num_instances,
        'num_instances_available': num_instances_available,
        'num_authors': num_authors,
        'num_visits': num_visits,
    }

    # Render the HTML template index.html with the data in the context variable.
    return render(request, 'index.html', context=context)


class BookListView(generic.ListView):
    """Generic class-based view for a list of books."""
    template_name = 'catalog/book_list.html'
    context_object_name = 'book_list'
    paginate_by = 10

    def get_queryset(self):
        return BOOKS


class BookDetailView(generic.DetailView):
    """Generic class-based detail view for a book."""
    template_name = 'catalog/book_detail.html'
    context_object_name = 'book'

    def get_object(self, queryset=None):
        book = find_by_id(BOOKS, self.kwargs.get('pk'))
        if book is None:
            from django.http import Http404
            raise Http404('Book not found')
        return book


class AuthorListView(generic.ListView):
    """Generic class-based list view for a list of authors."""
    template_name = 'catalog/author_list.html'
    context_object_name = 'author_list'
    paginate_by = 10

    def get_queryset(self):
        return AUTHORS


class AuthorDetailView(generic.DetailView):
    """Generic class-based detail view for an author."""
    template_name = 'catalog/author_detail.html'
    context_object_name = 'author'

    def get_object(self, queryset=None):
        author = find_by_id(AUTHORS, self.kwargs.get('pk'))
        if author is None:
            from django.http import Http404
            raise Http404('Author not found')
        return author


class GenreDetailView(generic.DetailView):
    """Generic class-based detail view for a genre."""
    template_name = 'catalog/genre_detail.html'
    context_object_name = 'genre'

    def get_object(self, queryset=None):
        genre = find_by_id(GENRES, self.kwargs.get('pk'))
        if genre is None:
            from django.http import Http404
            raise Http404('Genre not found')
        return genre


class GenreListView(generic.ListView):
    """Generic class-based view for a list of genres."""
    template_name = 'catalog/genre_list.html'
    context_object_name = 'genre_list'
    paginate_by = 10

    def get_queryset(self):
        return GENRES


class LanguageDetailView(generic.DetailView):
    """Generic class-based detail view for a language."""
    template_name = 'catalog/language_detail.html'
    context_object_name = 'language'

    def get_object(self, queryset=None):
        language = find_by_id(LANGUAGES, self.kwargs.get('pk'))
        if language is None:
            from django.http import Http404
            raise Http404('Language not found')
        return language


class LanguageListView(generic.ListView):
    """Generic class-based view for a list of languages."""
    template_name = 'catalog/language_list.html'
    context_object_name = 'language_list'
    paginate_by = 10

    def get_queryset(self):
        return LANGUAGES


class BookInstanceListView(generic.ListView):
    """Generic class-based view for a list of book copies."""
    template_name = 'catalog/bookinstance_list.html'
    context_object_name = 'bookinstance_list'
    paginate_by = 10

    def get_queryset(self):
        return BOOKINSTANCES


class BookInstanceDetailView(generic.DetailView):
    """Generic class-based detail view for a book copy."""
    template_name = 'catalog/bookinstance_detail.html'
    context_object_name = 'bookinstance'

    def get_object(self, queryset=None):
        instance = find_by_id(BOOKINSTANCES, self.kwargs.get('pk'))
        if instance is None:
            from django.http import Http404
            raise Http404('BookInstance not found')
        return instance

from django.contrib.auth.mixins import LoginRequiredMixin

class LoanedBooksByUserListView(LoginRequiredMixin, generic.ListView):
    """Generic class-based view listing books on loan to current user."""
    model = BookInstance
    template_name = 'catalog/bookinstance_list_borrowed_user.html'
    paginate_by = 10

    def get_queryset(self):
        return (
            BookInstance.objects.filter(borrower=self.request.user)
            .filter(status__exact=BookInstance.LoanStatus.ON_LOAN)
            .order_by('due_back')
        )

# Added as part of challenge!
from django.contrib.auth.mixins import PermissionRequiredMixin


class LoanedBooksAllListView(PermissionRequiredMixin, generic.ListView):
    """Generic class-based view listing all books on loan. Only visible to users with can_mark_returned permission."""
    model = BookInstance
    permission_required = 'catalog.can_mark_returned'
    template_name = 'catalog/bookinstance_list_borrowed_all.html'
    paginate_by = 10

    def get_queryset(self):
        return BookInstance.objects.filter(status__exact=BookInstance.LoanStatus.ON_LOAN).order_by('due_back')

from django.shortcuts import get_object_or_404
from django.http import HttpResponseRedirect
from django.urls import reverse
import datetime
from django.contrib.auth.decorators import login_required, permission_required
from catalog.forms import RenewBookForm


@login_required
@permission_required('catalog.can_mark_returned', raise_exception=True)
def renew_book_librarian(request, pk):
    """View function for renewing a specific BookInstance by librarian."""
    book_instance = get_object_or_404(BookInstance, pk=pk)

    # If this is a POST request then process the Form data
    if request.method == 'POST':

        # Create a form instance and populate it with data from the request (binding):
        form = RenewBookForm(request.POST)

        # Check if the form is valid:
        if form.is_valid():
            # process the data in form.cleaned_data as required (here we just write it to the model due_back field)
            book_instance.due_back = form.cleaned_data['renewal_date']
            book_instance.save()

            # redirect to a new URL:
            return HttpResponseRedirect(reverse('all-borrowed'))

    # If this is a GET (or any other method) create the default form
    else:
        proposed_renewal_date = datetime.date.today() + datetime.timedelta(weeks=3)
        form = RenewBookForm(initial={'renewal_date': proposed_renewal_date})

    context = {
        'form': form,
        'book_instance': book_instance,
    }

    return render(request, 'catalog/book_renew_librarian.html', context)


from django.views.generic.edit import CreateView, UpdateView, DeleteView
from django.urls import reverse_lazy
from django.db.models import RestrictedError
from django.contrib.auth.mixins import PermissionRequiredMixin
from .models import Author


class AuthorCreate(PermissionRequiredMixin, CreateView):
    model = Author
    fields = ['first_name', 'last_name', 'date_of_birth', 'date_of_death']
    initial = {'date_of_death': datetime.date(2023, 11, 11)}
    permission_required = 'catalog.add_author'

class AuthorUpdate(PermissionRequiredMixin, UpdateView):
    model = Author
    # Not recommended (potential security issue if more fields added)
    fields = '__all__'
    permission_required = 'catalog.change_author'

class AuthorDelete(PermissionRequiredMixin, DeleteView):
    model = Author
    success_url = reverse_lazy('authors')
    permission_required = 'catalog.delete_author'

    def form_valid(self, form):
        try:
            self.object.delete()
            return HttpResponseRedirect(self.success_url)
        except RestrictedError:
            return HttpResponseRedirect(
                reverse("author-delete", kwargs={"pk": self.object.pk})
            )

# Classes created for the forms challenge


class BookCreate(PermissionRequiredMixin, CreateView):
    model = Book
    fields = ['title', 'author', 'summary', 'isbn', 'genre', 'language']
    permission_required = 'catalog.add_book'


class BookUpdate(PermissionRequiredMixin, UpdateView):
    model = Book
    fields = ['title', 'author', 'summary', 'isbn', 'genre', 'language']
    permission_required = 'catalog.change_book'


class BookDelete(PermissionRequiredMixin, DeleteView):
    model = Book
    success_url = reverse_lazy('books')
    permission_required = 'catalog.delete_book'

    def form_valid(self, form):
        try:
            self.object.delete()
            return HttpResponseRedirect(self.success_url)
        except RestrictedError:
            return HttpResponseRedirect(
                reverse("book-delete", kwargs={"pk": self.object.pk})
            )


class GenreCreate(PermissionRequiredMixin, CreateView):
    model = Genre
    fields = ['name', ]
    permission_required = 'catalog.add_genre'


class GenreUpdate(PermissionRequiredMixin, UpdateView):
    model = Genre
    fields = ['name', ]
    permission_required = 'catalog.change_genre'


class GenreDelete(PermissionRequiredMixin, DeleteView):
    model = Genre
    success_url = reverse_lazy('genres')
    permission_required = 'catalog.delete_genre'


class LanguageCreate(PermissionRequiredMixin, CreateView):
    model = Language
    fields = ['name', ]
    permission_required = 'catalog.add_language'


class LanguageUpdate(PermissionRequiredMixin, UpdateView):
    model = Language
    fields = ['name', ]
    permission_required = 'catalog.change_language'


class LanguageDelete(PermissionRequiredMixin, DeleteView):
    model = Language
    success_url = reverse_lazy('languages')
    permission_required = 'catalog.delete_language'


class BookInstanceCreate(PermissionRequiredMixin, CreateView):
    model = BookInstance
    fields = ['book', 'imprint', 'due_back', 'borrower', 'status']
    permission_required = 'catalog.add_bookinstance'


class BookInstanceUpdate(PermissionRequiredMixin, UpdateView):
    model = BookInstance
    # fields = "__all__"
    fields = ['imprint', 'due_back', 'borrower', 'status']
    permission_required = 'catalog.change_bookinstance'


class BookInstanceDelete(PermissionRequiredMixin, DeleteView):
    model = BookInstance
    success_url = reverse_lazy('bookinstances')
    permission_required = 'catalog.delete_bookinstance'


import json
import time
from django.http import StreamingHttpResponse


def _int_param(value, default, minimum, maximum):
    try:
        parsed = int(value)
    except (TypeError, ValueError):
        return default
    return max(minimum, min(maximum, parsed))


def stream(request):
    """Stream SSE events, one at a time, with no login required."""
    total = _int_param(request.GET.get('chunks'), 5, 1, 20)
    delay_ms = _int_param(request.GET.get('delay_ms'), 250, 0, 1000)
    delay = delay_ms / 1000.0

    def event_stream():
        for index in range(1, total + 1):
            payload = json.dumps(
                {'index': index, 'total': total}, separators=(',', ':')
            )
            yield f'data: {payload}\n\n'
            if index < total and delay > 0:
                time.sleep(delay)

    response = StreamingHttpResponse(event_stream(), content_type='text/event-stream')
    response['Cache-Control'] = 'no-cache'
    response['X-Accel-Buffering'] = 'no'
    return response
