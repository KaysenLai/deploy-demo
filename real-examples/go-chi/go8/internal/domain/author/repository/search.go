package repository

import (
	"context"

	"codeberg.org/gmhafiz/go8/ent/gen"
	"codeberg.org/gmhafiz/go8/internal/domain/author"
)

func NewSearch(_ *gen.Client) *repository {
	return &repository{store: defaultStore}
}

// Search uses the same in-memory store as the author repository.
func (r *repository) Search(_ context.Context, f *author.Filter) ([]*author.Schema, int, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	resp, total := r.listLocked(f, false)
	for _, a := range resp {
		a.Books = nil
	}
	return resp, total, nil
}
