package repositories

import (
	"context"
	"fmt"
	"sort"
	"sync"
	"time"

	"github.com/nix-united/golang-echo-boilerplate/internal/models"

	"gorm.io/gorm"
)

// UserRepository is an in-memory implementation of the user repository.
// It never opens a database connection.
type UserRepository struct {
	mu     sync.RWMutex
	users  map[uint]models.User
	nextID uint
}

// NewUserRepository creates an in-memory user repository. Any arguments are
// accepted and ignored for compatibility with the previous gorm constructor.
func NewUserRepository(_ ...any) *UserRepository {
	return &UserRepository{
		users:  make(map[uint]models.User),
		nextID: 1,
	}
}

func (r *UserRepository) Create(ctx context.Context, user *models.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	if user.ID == 0 {
		user.ID = r.nextID
		r.nextID++
	} else if user.ID >= r.nextID {
		r.nextID = user.ID + 1
	}
	user.CreatedAt = now
	user.UpdatedAt = now
	user.DeletedAt = gorm.DeletedAt{}
	r.users[user.ID] = *user

	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uint) (models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, ok := r.users[id]
	if !ok {
		return models.User{}, fmt.Errorf("user %d not found: %w", id, models.ErrUserNotFound)
	}
	return user, nil
}

func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, user := range r.users {
		if user.Email == email {
			return user, nil
		}
	}
	return models.User{}, fmt.Errorf("user with email %q not found: %w", email, models.ErrUserNotFound)
}

func (r *UserRepository) CreateUserAndOAuthProvider(ctx context.Context, user *models.User, oAuthProvider *models.OAuthProviders) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	if user.ID == 0 {
		user.ID = r.nextID
		r.nextID++
	} else if user.ID >= r.nextID {
		r.nextID = user.ID + 1
	}
	user.CreatedAt = now
	user.UpdatedAt = now
	user.DeletedAt = gorm.DeletedAt{}
	r.users[user.ID] = *user

	if oAuthProvider != nil {
		oAuthProvider.UserID = user.ID
		oAuthProvider.ID = user.ID
		oAuthProvider.CreatedAt = now
		oAuthProvider.UpdatedAt = now
	}

	return nil
}

// GetUsers returns all users sorted by ID; used by tests if needed.
func (r *UserRepository) GetUsers(_ context.Context) ([]models.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	users := make([]models.User, 0, len(r.users))
	for _, user := range r.users {
		users = append(users, user)
	}
	sort.Slice(users, func(i, j int) bool { return users[i].ID < users[j].ID })
	return users, nil
}
