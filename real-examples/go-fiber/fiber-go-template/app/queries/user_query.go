package queries

import (
	"errors"
	"sync"

	"github.com/create-go-app/fiber-go-template/app/models"
	"github.com/google/uuid"
)

// UserQueries struct for in-memory user queries.
type UserQueries struct{}

var (
	usersMu   sync.RWMutex
	usersData = map[uuid.UUID]models.User{}
)

// NewUserQueries returns an in-memory UserQueries instance.
func NewUserQueries() *UserQueries { return &UserQueries{} }

// GetUserByID query for getting one User by given ID.
func (q *UserQueries) GetUserByID(id uuid.UUID) (models.User, error) {
	usersMu.RLock()
	defer usersMu.RUnlock()

	user, ok := usersData[id]
	if !ok {
		return models.User{}, errors.New("user not found")
	}
	return user, nil
}

// GetUserByEmail query for getting one User by given Email.
func (q *UserQueries) GetUserByEmail(email string) (models.User, error) {
	usersMu.RLock()
	defer usersMu.RUnlock()

	for _, user := range usersData {
		if user.Email == email {
			return user, nil
		}
	}
	return models.User{}, errors.New("user not found")
}

// CreateUser query for creating a new user by given email and password hash.
func (q *UserQueries) CreateUser(u *models.User) error {
	usersMu.Lock()
	defer usersMu.Unlock()

	usersData[u.ID] = *u
	return nil
}
