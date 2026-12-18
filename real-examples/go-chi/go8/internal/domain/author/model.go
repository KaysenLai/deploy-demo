package author

import (
	"errors"
	"time"

	"codeberg.org/gmhafiz/go8/internal/domain/book"
)

var ErrNotFound = errors.New("author not found")

type Schema struct {
	ID         uint64
	FirstName  string
	MiddleName string
	LastName   string
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
	Books      []*book.Schema
}
