package repository

import (
	"context"

	"codeberg.org/gmhafiz/go8/internal/domain/author"
)

// Cache is a pass-through cache in the database-free demo: no Redis client is
// created or contacted, and requests always reach the in-memory repository.
type Cache struct {
	service Author
}

//go:generate go run -mod=mod codeberg.org/gmhafiz/mirip/cmd/mirip@latest -rm -out redis_mock.go . AuthorRedisService
type AuthorRedisService interface {
	List(ctx context.Context, f *author.Filter) ([]*author.Schema, int, error)
	Update(ctx context.Context, toAuthor *author.UpdateRequest) (*author.Schema, error)
	Delete(ctx context.Context, id uint64) error
}

func NewRedisCache(service Author) *Cache {
	return &Cache{service: service}
}

func (c *Cache) List(ctx context.Context, f *author.Filter) ([]*author.Schema, int, error) {
	return c.service.List(ctx, f)
}

func (c *Cache) Update(ctx context.Context, toAuthor *author.UpdateRequest) (*author.Schema, error) {
	return c.service.Update(ctx, toAuthor)
}

func (c *Cache) Delete(ctx context.Context, id uint64) error {
	return c.service.Delete(ctx, id)
}
