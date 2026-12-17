package memstore

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/ardanlabs/service/business/domain/homebus"
	"github.com/ardanlabs/service/business/sdk/order"
	"github.com/ardanlabs/service/business/sdk/page"
	"github.com/ardanlabs/service/business/sdk/sqldb"
	"github.com/ardanlabs/service/business/types/home"
	"github.com/google/uuid"
)

// SeedHomeID is a fixed home id used for the in-memory seed home.
var SeedHomeID = uuid.MustParse("8c2d3e4f-5a6b-4c7d-9e0f-1a2b3c4d5e6f")

// HomeStore is an in-memory homebus.Storer.
type HomeStore struct {
	mu    sync.RWMutex
	homes []homebus.Home
}

var _ homebus.Storer = (*HomeStore)(nil)

// NewHomeStore creates a seeded in-memory home store.
func NewHomeStore() *HomeStore {
	now := time.Now()
	return &HomeStore{
		homes: []homebus.Home{
			{
				ID:     SeedHomeID,
				UserID: AdminUserID,
				Type:   home.MustParse("SINGLE FAMILY"),
				Address: homebus.Address{
					Address1: "123 Mockingbird Lane",
					ZipCode:  "10001",
					City:     "New York",
					State:    "NY",
					Country:  "US",
				},
				DateCreated: now,
				DateUpdated: now,
			},
		},
	}
}

func (s *HomeStore) NewWithTx(tx sqldb.CommitRollbacker) (homebus.Storer, error) {
	return s, nil
}

func (s *HomeStore) Create(ctx context.Context, hme homebus.Home) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.homes = append(s.homes, hme)
	return nil
}

func (s *HomeStore) Update(ctx context.Context, hme homebus.Home) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.homes {
		if s.homes[i].ID == hme.ID {
			s.homes[i] = hme
			return nil
		}
	}
	return homebus.ErrNotFound
}

func (s *HomeStore) Delete(ctx context.Context, hme homebus.Home) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.homes {
		if s.homes[i].ID == hme.ID {
			s.homes = append(s.homes[:i], s.homes[i+1:]...)
			return nil
		}
	}
	return homebus.ErrNotFound
}

func (s *HomeStore) Query(ctx context.Context, filter homebus.QueryFilter, orderBy order.By, pg page.Page) ([]homebus.Home, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := make([]homebus.Home, 0, len(s.homes))
	for _, hme := range s.homes {
		if !matchesHomeFilter(hme, filter) {
			continue
		}
		filtered = append(filtered, hme)
	}

	start, end := pageBounds(len(filtered), pg)
	return slices.Clone(filtered[start:end]), nil
}

func (s *HomeStore) Count(ctx context.Context, filter homebus.QueryFilter) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, hme := range s.homes {
		if matchesHomeFilter(hme, filter) {
			count++
		}
	}
	return count, nil
}

func (s *HomeStore) QueryByID(ctx context.Context, homeID uuid.UUID) (homebus.Home, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, hme := range s.homes {
		if hme.ID == homeID {
			return hme, nil
		}
	}
	return homebus.Home{}, homebus.ErrNotFound
}

func (s *HomeStore) QueryByUserID(ctx context.Context, userID uuid.UUID) ([]homebus.Home, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]homebus.Home, 0)
	for _, hme := range s.homes {
		if hme.UserID == userID {
			result = append(result, hme)
		}
	}
	return result, nil
}

func matchesHomeFilter(hme homebus.Home, filter homebus.QueryFilter) bool {
	if filter.ID != nil && hme.ID != *filter.ID {
		return false
	}
	if filter.UserID != nil && hme.UserID != *filter.UserID {
		return false
	}
	if filter.Type != nil && !hme.Type.Equal(*filter.Type) {
		return false
	}
	if filter.StartCreatedDate != nil && hme.DateCreated.Before(*filter.StartCreatedDate) {
		return false
	}
	if filter.EndCreatedDate != nil && hme.DateCreated.After(*filter.EndCreatedDate) {
		return false
	}
	return true
}
