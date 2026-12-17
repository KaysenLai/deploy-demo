package queries

import (
	"errors"
	"sync"
	"time"

	"github.com/create-go-app/fiber-go-template/app/models"
	"github.com/google/uuid"
)

// BookQueries struct for in-memory book queries.
type BookQueries struct{}

var (
	booksMu   sync.RWMutex
	booksData = map[uuid.UUID]models.Book{}
)

func init() {
	seedID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	seedUserID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	booksData[seedID] = models.Book{
		ID:         seedID,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		UserID:     seedUserID,
		Title:      "Mock Book",
		Author:     "mock-author",
		BookStatus: 1,
		BookAttrs: models.BookAttrs{
			Picture:     "",
			Description: "in-memory mock book",
			Rating:      5,
		},
	}
}

// NewBookQueries returns an in-memory BookQueries instance.
func NewBookQueries() *BookQueries { return &BookQueries{} }

// GetBooks method for getting all books.
func (q *BookQueries) GetBooks() ([]models.Book, error) {
	booksMu.RLock()
	defer booksMu.RUnlock()

	books := make([]models.Book, 0, len(booksData))
	for _, book := range booksData {
		books = append(books, book)
	}
	return books, nil
}

// GetBooksByAuthor method for getting all books by given author.
func (q *BookQueries) GetBooksByAuthor(author string) ([]models.Book, error) {
	booksMu.RLock()
	defer booksMu.RUnlock()

	books := []models.Book{}
	for _, book := range booksData {
		if book.Author == author {
			books = append(books, book)
		}
	}
	return books, nil
}

// GetBook method for getting one book by given ID.
func (q *BookQueries) GetBook(id uuid.UUID) (models.Book, error) {
	booksMu.RLock()
	defer booksMu.RUnlock()

	book, ok := booksData[id]
	if !ok {
		return models.Book{}, errors.New("book not found")
	}
	return book, nil
}

// CreateBook method for creating book by given Book object.
func (q *BookQueries) CreateBook(b *models.Book) error {
	booksMu.Lock()
	defer booksMu.Unlock()

	booksData[b.ID] = *b
	return nil
}

// UpdateBook method for updating book by given Book object.
func (q *BookQueries) UpdateBook(id uuid.UUID, b *models.Book) error {
	booksMu.Lock()
	defer booksMu.Unlock()

	existing, ok := booksData[id]
	if !ok {
		return errors.New("book not found")
	}
	existing.UpdatedAt = b.UpdatedAt
	existing.Title = b.Title
	existing.Author = b.Author
	existing.BookStatus = b.BookStatus
	existing.BookAttrs = b.BookAttrs
	booksData[id] = existing
	return nil
}

// DeleteBook method for delete book by given ID.
func (q *BookQueries) DeleteBook(id uuid.UUID) error {
	booksMu.Lock()
	defer booksMu.Unlock()

	if _, ok := booksData[id]; !ok {
		return errors.New("book not found")
	}
	delete(booksData, id)
	return nil
}
