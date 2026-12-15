package auth

import (
	"context"
	"time"

	"github.com/antoniopaya22/go-rest-template/v3/internal/platform/errs"
)

// refreshToken is a stored refresh token. Only the hash of the secret is kept.
type refreshToken struct {
	ID        int64
	UserID    int64
	FamilyID  string
	Hash      string
	ExpiresAt time.Time
	RevokedAt *time.Time
}

// refreshStore keeps refresh tokens in memory. Callers serialize access via
// Service.mu, which provides the same all-or-nothing semantics as a database
// transaction for token rotation.
type refreshStore struct {
	nextID int64
	byHash map[string]refreshToken
}

func newRefreshStore() *refreshStore {
	return &refreshStore{
		nextID: 1,
		byHash: make(map[string]refreshToken),
	}
}

func (s *refreshStore) create(_ context.Context, userID int64, familyID string, hash string, now time.Time, expiresAt time.Time) error {
	s.byHash[hash] = refreshToken{
		ID:        s.nextID,
		UserID:    userID,
		FamilyID:  familyID,
		Hash:      hash,
		ExpiresAt: expiresAt,
	}
	s.nextID++
	return nil
}

func (s *refreshStore) findByHash(_ context.Context, hash string) (refreshToken, error) {
	token, ok := s.byHash[hash]
	if !ok {
		return refreshToken{}, errs.NotFound("refresh token not found")
	}
	return token, nil
}

func (s *refreshStore) revoke(_ context.Context, id int64, now time.Time) error {
	for hash, token := range s.byHash {
		if token.ID == id && token.RevokedAt == nil {
			revoked := now
			token.RevokedAt = &revoked
			s.byHash[hash] = token
		}
	}
	return nil
}

func (s *refreshStore) revokeFamily(_ context.Context, familyID string, now time.Time) error {
	for hash, token := range s.byHash {
		if token.FamilyID == familyID && token.RevokedAt == nil {
			revoked := now
			token.RevokedAt = &revoked
			s.byHash[hash] = token
		}
	}
	return nil
}

func (s *refreshStore) deleteExpired(_ context.Context, userID int64, now time.Time) error {
	for hash, token := range s.byHash {
		if token.UserID == userID && token.ExpiresAt.Before(now) {
			delete(s.byHash, hash)
		}
	}
	return nil
}
