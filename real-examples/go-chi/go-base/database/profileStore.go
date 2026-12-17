package database

import (
	"database/sql"
	"time"

	"github.com/dhax/go-base/models"
)

// ProfileStore implements in-memory operations for profile management.
type ProfileStore struct {
	store *memoryStore
}

// NewProfileStore returns a ProfileStore backed by the in-memory store.
func NewProfileStore() *ProfileStore {
	return &ProfileStore{store: defaultMemoryStore}
}

// Get gets a profile by account ID.
func (s *ProfileStore) Get(accountID int) (*models.Profile, error) {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	for _, p := range s.store.profiles {
		if p.AccountID == accountID {
			return cloneProfile(p), nil
		}
	}
	p := &models.Profile{
		ID:        s.store.nextProfileID,
		AccountID: accountID,
		UpdatedAt: time.Now(),
		Theme:     "default",
	}
	s.store.nextProfileID++
	s.store.profiles[p.ID] = cloneProfile(p)
	return p, nil
}

// Update updates a profile.
func (s *ProfileStore) Update(p *models.Profile) error {
	if err := p.Validate(); err != nil {
		return err
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	for id, stored := range s.store.profiles {
		if stored.AccountID == p.AccountID {
			p.ID = id
			p.UpdatedAt = time.Now()
			s.store.profiles[id] = cloneProfile(p)
			return nil
		}
	}
	return sql.ErrNoRows
}
