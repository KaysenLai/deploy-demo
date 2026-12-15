package database

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"app/src/model"
	"app/src/utils"

	"github.com/google/uuid"
)

var (
	// ErrNotFound is returned when a record does not exist in the in-memory store.
	ErrNotFound = errors.New("record not found")
	// ErrDuplicatedKey is returned when a unique field conflicts.
	ErrDuplicatedKey = errors.New("duplicated key")
)

// Store is a process-local in-memory replacement for the database connection.
type Store struct {
	mu     sync.RWMutex
	users  map[uuid.UUID]*model.User
	tokens map[uuid.UUID]*model.Token
}

var defaultStore = NewStore()

// NewStore creates an empty in-memory store.
func NewStore() *Store {
	return &Store{
		users:  make(map[uuid.UUID]*model.User),
		tokens: make(map[uuid.UUID]*model.Token),
	}
}

// Connect keeps the historical entrypoint but returns an in-memory store only.
// No external database connection is created.
func Connect(dbHost, dbName string) *Store {
	utils.Log.Infof("database connection disabled, using in-memory store (host=%s db=%s)", dbHost, dbName)
	return defaultStore
}

func cloneUser(u *model.User) *model.User {
	if u == nil {
		return nil
	}
	copied := *u
	return &copied
}

func cloneToken(t *model.Token) *model.Token {
	if t == nil {
		return nil
	}
	copied := *t
	return &copied
}

// CreateUser inserts a user into the in-memory store.
func (s *Store) CreateUser(user *model.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if user.ID == uuid.Nil {
		user.ID = uuid.New()
	}
	for _, existing := range s.users {
		if strings.EqualFold(existing.Email, user.Email) {
			return ErrDuplicatedKey
		}
	}
	now := time.Now()
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	user.UpdatedAt = now
	s.users[user.ID] = cloneUser(user)
	return nil
}

// SaveUser updates an existing user in the in-memory store.
func (s *Store) SaveUser(user *model.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[user.ID]; !ok {
		return ErrNotFound
	}
	for id, existing := range s.users {
		if id != user.ID && strings.EqualFold(existing.Email, user.Email) {
			return ErrDuplicatedKey
		}
	}
	user.UpdatedAt = time.Now()
	s.users[user.ID] = cloneUser(user)
	return nil
}

// GetUserByID returns a copy of the user with the given ID.
func (s *Store) GetUserByID(id uuid.UUID) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return cloneUser(user), nil
}

// GetUserByEmail returns a copy of the user with the given email.
func (s *Store) GetUserByEmail(email string) (*model.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, user := range s.users {
		if strings.EqualFold(user.Email, email) {
			return cloneUser(user), nil
		}
	}
	return nil, ErrNotFound
}

// GetUsers returns users ordered by creation time, optionally filtered and paginated.
func (s *Store) GetUsers(search string, offset, limit int) ([]model.User, int64, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	needle := strings.ToLower(strings.TrimSpace(search))
	filtered := make([]*model.User, 0, len(s.users))
	for _, user := range s.users {
		if needle != "" {
			haystack := strings.ToLower(user.Name + " " + user.Email + " " + user.Role)
			if !strings.Contains(haystack, needle) {
				continue
			}
		}
		filtered = append(filtered, cloneUser(user))
	}
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
	})

	total := int64(len(filtered))
	if offset < 0 {
		offset = 0
	}
	if offset > len(filtered) {
		offset = len(filtered)
	}
	end := len(filtered)
	if limit > 0 && offset+limit < end {
		end = offset + limit
	}

	result := make([]model.User, 0, end-offset)
	for _, user := range filtered[offset:end] {
		result = append(result, *user)
	}
	return result, total, nil
}

// DeleteUser removes a user by ID.
func (s *Store) DeleteUser(id uuid.UUID) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return ErrNotFound
	}
	delete(s.users, id)
	return nil
}

// CreateToken stores a token document in memory.
func (s *Store) CreateToken(token *model.Token) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if token.ID == uuid.Nil {
		token.ID = uuid.New()
	}
	now := time.Now()
	if token.CreatedAt.IsZero() {
		token.CreatedAt = now
	}
	token.UpdatedAt = now
	s.tokens[token.ID] = cloneToken(token)
	return nil
}

// DeleteTokensByTypeAndUser removes tokens for a user with a specific type.
func (s *Store) DeleteTokensByTypeAndUser(tokenType, userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, token := range s.tokens {
		if token.Type == tokenType && token.UserID.String() == userID {
			delete(s.tokens, id)
		}
	}
	return nil
}

// DeleteTokensByUser removes all tokens for a user.
func (s *Store) DeleteTokensByUser(userID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for id, token := range s.tokens {
		if token.UserID.String() == userID {
			delete(s.tokens, id)
		}
	}
	return nil
}

// GetTokenByToken looks up a token document by its token string.
func (s *Store) GetTokenByToken(tokenStr string) (*model.Token, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, token := range s.tokens {
		if token.Token == tokenStr {
			return cloneToken(token), nil
		}
	}
	return nil, ErrNotFound
}
