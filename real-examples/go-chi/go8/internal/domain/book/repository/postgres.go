package repository

import (
	"context"
	"database/sql"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"

	"codeberg.org/gmhafiz/go8/internal/domain/book"
	"codeberg.org/gmhafiz/go8/internal/utility/message"
)

//go:generate go run -mod=mod codeberg.org/gmhafiz/mirip/cmd/mirip@latest -rm -pkg repository -out repo_mock.go . Book
type Book interface {
	Create(ctx context.Context, book *book.CreateRequest) (uint64, error)
	List(ctx context.Context, f *book.Filter) ([]*book.Schema, error)
	Read(ctx context.Context, bookID uint64) (*book.Schema, error)
	Update(ctx context.Context, book *book.UpdateRequest) error
	Delete(ctx context.Context, bookID uint64) error
	Search(ctx context.Context, req *book.Filter) ([]*book.Schema, error)
}

// bookRepository keeps books in memory for the database-free demo.
type bookRepository struct {
	mu     sync.RWMutex
	nextID uint64
	books  map[uint64]*book.Schema
}

const (
	InsertIntoBooks         = "INSERT INTO books (title, published_date, image_url, description) VALUES ($1, $2, $3, $4) RETURNING id"
	SelectFromBooks         = "SELECT * FROM books ORDER BY created_at DESC"
	SelectFromBooksPaginate = "SELECT * FROM books ORDER BY created_at DESC LIMIT $1 OFFSET $2"
	SelectBookByID          = "SELECT * FROM books where id = $1"
	UpdateBook              = "UPDATE books set title = $1, description = $2, published_date = $3, image_url = $4 where id = $5 RETURNING id"
	DeleteByID              = "DELETE FROM books where id = ($1) RETURNING id"
	SearchBooks             = "SELECT * FROM books where title like '%' || $1 || '%' and description like '%'|| $2 || '%' ORDER BY published_date DESC"
	SearchBooksPaginate     = "SELECT * FROM books where title like '%' || '%' || $1 || '%' || '%' and description like '%'|| $2 || '%' ORDER BY published_date DESC LIMIT $3 OFFSET $4"
)

func New(_ *sqlx.DB) *bookRepository {
	return &bookRepository{
		nextID: 1,
		books:  make(map[uint64]*book.Schema),
	}
}

func parseDate(value string) time.Time {
	for _, layout := range []string{time.RFC3339, "2006-01-02", "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t
		}
	}
	return time.Time{}
}

func cloneBook(b *book.Schema) *book.Schema {
	if b == nil {
		return nil
	}
	c := *b
	return &c
}

func paginate(items []*book.Schema, limit, offset int, disablePaging bool) []*book.Schema {
	if disablePaging {
		return items
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return []*book.Schema{}
	}
	if limit <= 0 {
		limit = len(items)
	}
	end := offset + limit
	if end > len(items) {
		end = len(items)
	}
	return items[offset:end]
}

func (r *bookRepository) Create(_ context.Context, req *book.CreateRequest) (uint64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	now := time.Now().UTC()
	id := r.nextID
	r.nextID++
	r.books[id] = &book.Schema{
		ID:            id,
		Title:         req.Title,
		PublishedDate: parseDate(req.PublishedDate),
		ImageURL:      req.ImageURL,
		Description:   req.Description,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	return id, nil
}

func sortedBooks(m map[uint64]*book.Schema) []*book.Schema {
	ids := make([]uint64, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] > ids[j] })
	list := make([]*book.Schema, 0, len(ids))
	for _, id := range ids {
		list = append(list, cloneBook(m[id]))
	}
	return list
}

func (r *bookRepository) List(_ context.Context, f *book.Filter) ([]*book.Schema, error) {
	if f == nil {
		return nil, errors.New("filter cannot be nil")
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	all := sortedBooks(r.books)
	if f.Base.DisablePaging {
		return all, nil
	}
	return paginate(all, f.Base.Limit, f.Base.Offset, false), nil
}

func (r *bookRepository) Read(_ context.Context, bookID uint64) (*book.Schema, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	b, ok := r.books[bookID]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return cloneBook(b), nil
}

func (r *bookRepository) Update(_ context.Context, req *book.UpdateRequest) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.books[req.ID]
	if !ok {
		return sql.ErrNoRows
	}
	b.Title = req.Title
	b.Description = req.Description
	b.PublishedDate = parseDate(req.PublishedDate)
	b.ImageURL = req.ImageURL
	b.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *bookRepository) Delete(_ context.Context, bookID uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.books[bookID]; !ok {
		return errors.New("ID not found")
	}
	delete(r.books, bookID)
	return nil
}

func (r *bookRepository) Search(_ context.Context, f *book.Filter) ([]*book.Schema, error) {
	if f == nil {
		return nil, errors.New("filter cannot be nil")
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	title := strings.ToLower(strings.TrimSpace(f.Title))
	desc := strings.ToLower(strings.TrimSpace(f.Description))
	matches := make([]*book.Schema, 0)
	for _, b := range sortedBooks(r.books) {
		if title != "" && !strings.Contains(strings.ToLower(b.Title), title) {
			continue
		}
		if desc != "" && !strings.Contains(strings.ToLower(b.Description), desc) {
			continue
		}
		matches = append(matches, b)
	}
	sort.SliceStable(matches, func(i, j int) bool {
		return matches[i].PublishedDate.After(matches[j].PublishedDate)
	})
	return paginate(matches, f.Base.Limit, f.Base.Offset, f.Base.DisablePaging), nil
}

var _ = message.ErrFetchingBook
