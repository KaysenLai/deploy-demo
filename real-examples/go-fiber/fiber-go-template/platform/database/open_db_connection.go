package database

import (
	"github.com/create-go-app/fiber-go-template/app/queries"
)

// Queries struct for collect all app queries.
type Queries struct {
	*queries.UserQueries // load queries from User model
	*queries.BookQueries // load queries from Book model
}

// OpenDBConnection returns in-memory query implementations.
// No external database (PostgreSQL/MySQL) connection is established.
func OpenDBConnection() (*Queries, error) {
	return &Queries{
		UserQueries: queries.NewUserQueries(),
		BookQueries: queries.NewBookQueries(),
	}, nil
}
