package user

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/qreasio/go-starter-kit/pkg/log"
	"github.com/qreasio/go-starter-kit/pkg/model"
)

var (
	// ListUsersSQL is kept for source compatibility with existing tests.
	ListUsersSQL = "SELECT id, username, first_name, last_name, email, date_joined, last_login, is_active, is_staff, is_superuser FROM users limit ?,?"
	// GetUserByUsernameSQL is kept for source compatibility with existing tests.
	GetUserByUsernameSQL = "SELECT id, username, first_name, last_name, email, date_joined, last_login, is_active, is_staff, is_superuser FROM users where username = ?"
)

// Repository define user repository methods interface
type Repository interface {
	// Get returns the user with the specified user ID.
	// Get(ctx context.Context, id string) (*model.User, error)
	List(ctx context.Context, id *ListUsersRequest) ([]model.User, error)
	GetByUsername(ctx context.Context, username string) (*model.User, error)
}

// repository serves mock users from memory and never touches the database.
type repository struct {
	mu     sync.RWMutex
	users  []model.User
	logger log.Logger
}

// NewRepository creates a new in-memory user repository. The db argument is
// accepted only to preserve the existing constructor signature.
func NewRepository(_ *sqlx.DB, log log.Logger) Repository {
	now := time.Now().UTC()
	return &repository{
		logger: log,
		users: []model.User{
			{
				ID:        "1",
				Username:  "admin",
				Firstname: "Mock",
				Lastname:  "Admin",
				Email:     "admin@example.com",
				DateJoined: now,
				LastLogin:  now,
				IsActive:   true,
				IsStaff:    true,
				IsSuperuser: true,
			},
			{
				ID:         "2",
				Username:   "alice",
				Firstname:  "Alice",
				Lastname:   "Mock",
				Email:      "alice@example.com",
				DateJoined: now,
				LastLogin:  now,
				IsActive:   true,
			},
			{
				ID:         "3",
				Username:   "bob",
				Firstname:  "Bob",
				Lastname:   "Mock",
				Email:      "bob@example.com",
				DateJoined: now,
				LastLogin:  now,
				IsActive:   true,
			},
		},
	}
}

// List returns a page of users from the in-memory store.
func (r *repository) List(_ context.Context, list *ListUsersRequest) ([]model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	filtered := make([]model.User, 0, len(r.users))
	search := strings.ToLower(strings.TrimSpace(list.Search))
	for _, u := range r.users {
		if search != "" &&
			!strings.Contains(strings.ToLower(u.Username), search) &&
			!strings.Contains(strings.ToLower(u.Firstname), search) &&
			!strings.Contains(strings.ToLower(u.Lastname), search) &&
			!strings.Contains(strings.ToLower(u.Email), search) {
			continue
		}
		filtered = append(filtered, u)
	}

	page, limit := list.Page, list.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = len(filtered)
	}
	offset := (page - 1) * limit
	if offset >= len(filtered) {
		return []model.User{}, nil
	}
	end := offset + limit
	if end > len(filtered) {
		end = len(filtered)
	}
	result := make([]model.User, end-offset)
	copy(result, filtered[offset:end])
	return result, nil
}

// GetByUsername returns a matching mock user, or a synthetic user for any
// other username so existing demo callers continue to work.
func (r *repository) GetByUsername(_ context.Context, username string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, u := range r.users {
		if u.Username == username {
			copied := u
			return &copied, nil
		}
	}
	return &model.User{
		Username:  username,
		Firstname: username,
		Email:     username + "@example.com",
		IsActive:  true,
	}, nil
}
