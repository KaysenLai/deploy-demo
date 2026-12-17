package database

import (
	"database/sql"
	"time"

	"github.com/dhax/go-base/auth/jwt"
	"github.com/dhax/go-base/auth/pwdless"
)

// AuthStore implements in-memory operations for account authentication.
type AuthStore struct {
	store *memoryStore
}

// NewAuthStore returns an AuthStore backed by the in-memory store.
func NewAuthStore() *AuthStore {
	return &AuthStore{store: defaultMemoryStore}
}

// GetAccount returns an account by ID.
func (s *AuthStore) GetAccount(id int) (*pwdless.Account, error) {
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

// GetAccountByEmail returns an account by email.
func (s *AuthStore) GetAccountByEmail(e string) (*pwdless.Account, error) {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	a := s.store.findAccountByEmailLocked(e)
	if a == nil {
		return nil, sql.ErrNoRows
	}
	return cloneAccount(a), nil
}

// UpdateAccount updates account data related to authentication.
func (s *AuthStore) UpdateAccount(a *pwdless.Account) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	stored, ok := s.store.accounts[a.ID]
	if !ok {
		return sql.ErrNoRows
	}
	stored.LastLogin = a.LastLogin
	stored.UpdatedAt = time.Now()
	return nil
}

// GetToken returns a refresh token by token value.
func (s *AuthStore) GetToken(t string) (*jwt.Token, error) {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	token := s.store.findTokenByValueLocked(t)
	if token == nil {
		return nil, sql.ErrNoRows
	}
	return cloneToken(token), nil
}

// CreateOrUpdateToken creates or updates an existing refresh token.
func (s *AuthStore) CreateOrUpdateToken(t *jwt.Token) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	now := time.Now()
	if t.ID == 0 {
		t.ID = s.store.nextTokenID
		s.store.nextTokenID++
		if t.CreatedAt.IsZero() {
			t.CreatedAt = now
		}
		t.UpdatedAt = now
		s.store.tokens[t.ID] = cloneToken(t)
		return nil
	}
	if _, ok := s.store.tokens[t.ID]; !ok {
		return sql.ErrNoRows
	}
	t.UpdatedAt = now
	s.store.tokens[t.ID] = cloneToken(t)
	return nil
}

// DeleteToken deletes a refresh token.
func (s *AuthStore) DeleteToken(t *jwt.Token) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	if t.ID != 0 {
		delete(s.store.tokens, t.ID)
		return nil
	}
	for id, token := range s.store.tokens {
		if token.Token == t.Token {
			delete(s.store.tokens, id)
			break
		}
	}
	return nil
}

// PurgeExpiredToken deletes expired refresh tokens.
func (s *AuthStore) PurgeExpiredToken() error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	now := time.Now()
	for id, token := range s.store.tokens {
		if token.Expiry.Before(now) {
			delete(s.store.tokens, id)
		}
	}
	return nil
}
