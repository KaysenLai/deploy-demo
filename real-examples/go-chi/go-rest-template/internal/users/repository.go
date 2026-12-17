package users

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/antoniopaya22/go-rest-template/v3/internal/platform/errs"
	"github.com/antoniopaya22/go-rest-template/v3/internal/platform/httpx"
)

// Repository stores users in memory. It keeps the same API as the original
// relational repository so the service and HTTP layers stay unchanged.
type Repository struct {
	mu     sync.RWMutex
	nextID int64
	users  map[int64]User
}

// NewRepository creates an in-memory user repository.
func NewRepository() *Repository {
	return &Repository{
		nextID: 1,
		users:  make(map[int64]User),
	}
}

// List returns up to page.Limit+1 users after the page cursor, ordered by id.
func (r *Repository) List(_ context.Context, filter Filter, page httpx.PageRequest) ([]User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids := make([]int64, 0, len(r.users))
	for id := range r.users {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })

	list := make([]User, 0, page.Limit)
	for _, id := range ids {
		user := r.users[id]
		if user.ID <= page.After {
			continue
		}
		if filter.Username != "" && !strings.Contains(strings.ToLower(user.Username), strings.ToLower(filter.Username)) {
			continue
		}
		if filter.Role != "" && user.Role != filter.Role {
			continue
		}
		list = append(list, user)
		if len(list) == page.Limit+1 {
			break
		}
	}
	return list, nil
}

// GetByID returns a user by identifier.
func (r *Repository) GetByID(_ context.Context, id int64) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, ok := r.users[id]
	if !ok {
		return User{}, errs.NotFound("user not found")
	}
	return user, nil
}

// GetByUsername returns a user by username.
func (r *Repository) GetByUsername(_ context.Context, username string) (User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if user.Username == username {
			return user, nil
		}
	}
	return User{}, errs.NotFound("user not found")
}

// Create stores a user and returns it with its generated fields.
func (r *Repository) Create(_ context.Context, user User) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.users {
		if existing.Username == user.Username {
			return User{}, errs.Conflict("username already exists")
		}
	}
	now := timestamp()
	user.ID = r.nextID
	r.nextID++
	user.Version = 1
	user.CreatedAt = now
	user.UpdatedAt = now
	r.users[user.ID] = user
	return user, nil
}

// Update stores a modified user when its version still matches.
func (r *Repository) Update(_ context.Context, user User) (User, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	stored, ok := r.users[user.ID]
	if !ok || stored.Version != user.Version {
		return User{}, errs.Wrap(errs.CodeConflict, "user was modified by another request", errs.NotFound("user not found"))
	}
	user.CreatedAt = stored.CreatedAt
	user.UpdatedAt = timestamp()
	user.Version = stored.Version + 1
	r.users[user.ID] = user
	return user, nil
}

// Delete removes a user.
func (r *Repository) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.users[id]; !ok {
		return errs.NotFound("user not found")
	}
	delete(r.users, id)
	return nil
}

func timestamp() time.Time {
	return time.Now().UTC().Truncate(time.Microsecond)
}
