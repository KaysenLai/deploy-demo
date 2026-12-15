package repository

import (
	"context"
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"codeberg.org/gmhafiz/go8/ent/gen"
	"codeberg.org/gmhafiz/go8/internal/domain/author"
	"codeberg.org/gmhafiz/go8/internal/domain/book"
)

type memoryStore struct {
	mu           sync.RWMutex
	nextAuthorID uint64
	nextBookID   uint64
	authors      map[uint64]*author.Schema
}

func newMemoryStore() *memoryStore {
	return &memoryStore{
		nextAuthorID: 1,
		nextBookID:   1,
		authors:      make(map[uint64]*author.Schema),
	}
}

var defaultStore = newMemoryStore()

type repository struct {
	store *memoryStore
}

//go:generate go run -mod=mod codeberg.org/gmhafiz/mirip/cmd/mirip@latest -rm -out postgres_mock.go . Author Searcher
type Author interface {
	Create(ctx context.Context, a *author.CreateRequest) (*author.Schema, error)
	List(ctx context.Context, f *author.Filter) ([]*author.Schema, int, error)
	Read(ctx context.Context, id uint64) (*author.Schema, error)
	Update(ctx context.Context, toAuthor *author.UpdateRequest) (*author.Schema, error)
	Delete(ctx context.Context, authorID uint64) error
}

type Searcher interface {
	Search(ctx context.Context, f *author.Filter) ([]*author.Schema, int, error)
}

func New(_ *gen.Client) *repository {
	return &repository{store: defaultStore}
}

func parseDate(value string) time.Time {
	for _, layout := range []string{time.RFC3339, "2006-01-02", "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, value); err == nil {
			return t
		}
	}
	return time.Time{}
}

func cloneAuthor(a *author.Schema, withBooks bool) *author.Schema {
	if a == nil {
		return nil
	}
	c := *a
	if a.DeletedAt != nil {
		deleted := *a.DeletedAt
		c.DeletedAt = &deleted
	}
	if withBooks && a.Books != nil {
		c.Books = make([]*book.Schema, 0, len(a.Books))
		for _, b := range a.Books {
			if b == nil {
				continue
			}
			bc := *b
			c.Books = append(c.Books, &bc)
		}
	} else if !withBooks {
		c.Books = nil
	}
	return &c
}

func matchesFilter(a *author.Schema, f *author.Filter) bool {
	if f == nil {
		return true
	}
	if f.FirstName != "" && !strings.Contains(strings.ToLower(a.FirstName), strings.ToLower(f.FirstName)) {
		return false
	}
	if f.MiddleName != "" && !strings.Contains(strings.ToLower(a.MiddleName), strings.ToLower(f.MiddleName)) {
		return false
	}
	if f.LastName != "" && !strings.Contains(strings.ToLower(a.LastName), strings.ToLower(f.LastName)) {
		return false
	}
	return true
}

func (r *repository) activeAuthorsLocked() []*author.Schema {
	ids := make([]uint64, 0, len(r.store.authors))
	for id, a := range r.store.authors {
		if a.DeletedAt == nil {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	list := make([]*author.Schema, 0, len(ids))
	for _, id := range ids {
		list = append(list, r.store.authors[id])
	}
	return list
}

func (r *repository) Create(_ context.Context, request *author.CreateRequest) (*author.Schema, error) {
	if request == nil {
		return nil, errors.New("request cannot be nil")
	}
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	now := time.Now().UTC()
	authorID := r.store.nextAuthorID
	r.store.nextAuthorID++

	books := make([]*book.Schema, 0, len(request.Books))
	for _, b := range request.Books {
		bookID := r.store.nextBookID
		r.store.nextBookID++
		books = append(books, &book.Schema{
			ID:            bookID,
			Title:         b.Title,
			PublishedDate: parseDate(b.PublishedDate),
			Description:   b.Description,
			CreatedAt:     now,
			UpdatedAt:     now,
		})
	}

	created := &author.Schema{
		ID:         authorID,
		FirstName:  request.FirstName,
		MiddleName: request.MiddleName,
		LastName:   request.LastName,
		CreatedAt:  now,
		UpdatedAt:  now,
		Books:      books,
	}
	r.store.authors[authorID] = created
	return cloneAuthor(created, true), nil
}

func (r *repository) listLocked(f *author.Filter, withBooks bool) ([]*author.Schema, int) {
	active := r.activeAuthorsLocked()
	total := len(active)
	matched := make([]*author.Schema, 0, len(active))
	for _, a := range active {
		if matchesFilter(a, f) {
			matched = append(matched, a)
		}
	}
	if f == nil {
		return cloneList(matched, withBooks), total
	}
	offset, limit := f.Base.Offset, f.Base.Limit
	if f.Base.DisablePaging {
		return cloneList(matched, withBooks), total
	}
	if offset < 0 {
		offset = 0
	}
	if offset >= len(matched) {
		return []*author.Schema{}, total
	}
	if limit <= 0 {
		limit = len(matched)
	}
	end := offset + limit
	if end > len(matched) {
		end = len(matched)
	}
	return cloneList(matched[offset:end], withBooks), total
}

func cloneList(items []*author.Schema, withBooks bool) []*author.Schema {
	resp := make([]*author.Schema, 0, len(items))
	for _, a := range items {
		resp = append(resp, cloneAuthor(a, withBooks))
	}
	return resp
}

func (r *repository) List(_ context.Context, f *author.Filter) ([]*author.Schema, int, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	resp, total := r.listLocked(f, true)
	return resp, total, nil
}

func (r *repository) Read(_ context.Context, id uint64) (*author.Schema, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	a, ok := r.store.authors[id]
	if !ok || a.DeletedAt != nil {
		return nil, errors.New("author not found")
	}
	return cloneAuthor(a, true), nil
}

func (r *repository) Update(_ context.Context, req *author.UpdateRequest) (*author.Schema, error) {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	a, ok := r.store.authors[req.ID]
	if !ok || a.DeletedAt != nil {
		return nil, errors.New("author not found")
	}
	a.FirstName = req.FirstName
	a.MiddleName = req.MiddleName
	a.LastName = req.LastName
	a.UpdatedAt = time.Now().UTC()
	return cloneAuthor(a, true), nil
}

func (r *repository) Delete(_ context.Context, authorID uint64) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	a, ok := r.store.authors[authorID]
	if !ok || a.DeletedAt != nil {
		return errors.New("author not found")
	}
	now := time.Now().UTC()
	a.DeletedAt = &now
	a.UpdatedAt = now
	return nil
}
