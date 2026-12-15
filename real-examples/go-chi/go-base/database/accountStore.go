package database

import (
	"database/sql"
	"time"

	"github.com/dhax/go-base/auth/jwt"
	"github.com/dhax/go-base/auth/pwdless"
)

// AccountStore implements in-memory operations for account management by user.
type AccountStore struct {
	store *memoryStore
}

// NewAccountStore returns an AccountStore backed by the in-memory store.
func NewAccountStore() *AccountStore {
	return &AccountStore{store: defaultMemoryStore}
}

// Get an account by ID.
func (s *AccountStore) Get(id int) (*pwdless.Account, error) {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	a, ok := s.store.accounts[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	c := cloneAccount(a)
	c.Token = s.store.tokensForAccountLocked(id)
	return c, nil
}

// Update an account.
func (s *AccountStore) Update(a *pwdless.Account) error {
	if err := a.Validate(); err != nil {
		return err
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	stored, ok := s.store.accounts[a.ID]
	if !ok {
		return sql.ErrNoRows
	}
	stored.Email = a.Email
	stored.Name = a.Name
	stored.UpdatedAt = time.Now()
	a.UpdatedAt = stored.UpdatedAt
	return nil
}

// Delete an account.
func (s *AccountStore) Delete(a *pwdless.Account) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	if _, ok := s.store.accounts[a.ID]; !ok {
		return sql.ErrNoRows
	}
	s.store.deleteAccountLocked(a.ID)
	return nil
}

// UpdateToken updates a jwt refresh token.
func (s *AccountStore) UpdateToken(t *jwt.Token) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	stored, ok := s.store.tokens[t.ID]
	if !ok {
		return sql.ErrNoRows
	}
	stored.Identifier = t.Identifier
	stored.UpdatedAt = time.Now()
	return nil
}

// DeleteToken deletes a jwt refresh token.
func (s *AccountStore) DeleteToken(t *jwt.Token) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	delete(s.store.tokens, t.ID)
	return nil
}
