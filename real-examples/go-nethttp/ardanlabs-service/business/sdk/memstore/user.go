// Package memstore provides in-memory implementations of the domain Storer
// interfaces so the sales service can run without any database connection.
package memstore

import (
	"context"
	"net/mail"
	"slices"
	"sync"
	"time"

	"github.com/ardanlabs/service/business/domain/userbus"
	"github.com/ardanlabs/service/business/sdk/order"
	"github.com/ardanlabs/service/business/sdk/page"
	"github.com/ardanlabs/service/business/sdk/sqldb"
	"github.com/ardanlabs/service/business/types/name"
	"github.com/ardanlabs/service/business/types/role"
	"github.com/google/uuid"
)

// Seed user identifiers matching the original SQLite seed data.
var (
	AdminUserID = uuid.MustParse("5cf37266-3473-4006-984f-9325122678b7")
	UserUserID  = uuid.MustParse("45b5fbd3-755f-4379-8f07-a58d4a30fa2f")
)

// UserStore is an in-memory userbus.Storer.
type UserStore struct {
	mu    sync.RWMutex
	users []userbus.User
}

var _ userbus.Storer = (*UserStore)(nil)

// NewUserStore creates a seeded in-memory user store.
func NewUserStore() *UserStore {
	now := time.Now()
	adminHash := []byte("$2a$10$1ggfMVZV6Js0ybvJufLRUOWHS5f6KneuP0XwwHpJ8L8ipdry9f2/a")
	userHash := []byte("$2a$10$9/XASPKBbJKVfCAZKDH.UuhsuALDr5vVm6VrYA9VFR8rccK86C1hW")

	return &UserStore{
		users: []userbus.User{
			{
				ID:           AdminUserID,
				Name:         name.MustParse("Admin Gopher"),
				Email:        mail.Address{Address: "admin@example.com"},
				Roles:        []role.Role{role.Admin},
				PasswordHash: adminHash,
				Enabled:      true,
				DateCreated:  now,
				DateUpdated:  now,
			},
			{
				ID:           UserUserID,
				Name:         name.MustParse("User Gopher"),
				Email:        mail.Address{Address: "user@example.com"},
				Roles:        []role.Role{role.User},
				PasswordHash: userHash,
				Enabled:      true,
				DateCreated:  now,
				DateUpdated:  now,
			},
		},
	}
}

func (s *UserStore) NewWithTx(tx sqldb.CommitRollbacker) (userbus.Storer, error) {
	return s, nil
}

func (s *UserStore) Create(ctx context.Context, usr userbus.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, existing := range s.users {
		if existing.Email.Address == usr.Email.Address {
			return userbus.ErrUniqueEmail
		}
	}

	usr.Roles = slices.Clone(usr.Roles)
	usr.PasswordHash = slices.Clone(usr.PasswordHash)
	usr.Department = usr.Department
	s.users = append(s.users, usr)
	return nil
}

func (s *UserStore) Update(ctx context.Context, usr userbus.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.users {
		if s.users[i].ID == usr.ID {
			s.users[i] = usr
			return nil
		}
	}
	return userbus.ErrNotFound
}

func (s *UserStore) Delete(ctx context.Context, usr userbus.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.users {
		if s.users[i].ID == usr.ID {
			s.users = append(s.users[:i], s.users[i+1:]...)
			return nil
		}
	}
	return userbus.ErrNotFound
}

func (s *UserStore) Query(ctx context.Context, filter userbus.QueryFilter, orderBy order.By, pg page.Page) ([]userbus.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	filtered := make([]userbus.User, 0, len(s.users))
	for _, usr := range s.users {
		if !matchesUserFilter(usr, filter) {
			continue
		}
		filtered = append(filtered, usr)
	}

	start, end := pageBounds(len(filtered), pg)
	return slices.Clone(filtered[start:end]), nil
}

func (s *UserStore) Count(ctx context.Context, filter userbus.QueryFilter) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	count := 0
	for _, usr := range s.users {
		if matchesUserFilter(usr, filter) {
			count++
		}
	}
	return count, nil
}

func (s *UserStore) QueryByID(ctx context.Context, userID uuid.UUID) (userbus.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, usr := range s.users {
		if usr.ID == userID {
			return usr, nil
		}
	}
	return userbus.User{}, userbus.ErrNotFound
}

func (s *UserStore) QueryByEmail(ctx context.Context, email mail.Address) (userbus.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, usr := range s.users {
		if usr.Email.Address == email.Address {
			return usr, nil
		}
	}
	return userbus.User{}, userbus.ErrNotFound
}

func matchesUserFilter(usr userbus.User, filter userbus.QueryFilter) bool {
	if filter.ID != nil && usr.ID != *filter.ID {
		return false
	}
	if filter.Name != nil && !usr.Name.Equal(*filter.Name) {
		return false
	}
	if filter.Email != nil && usr.Email.Address != filter.Email.Address {
		return false
	}
	if filter.StartCreatedDate != nil && usr.DateCreated.Before(*filter.StartCreatedDate) {
		return false
	}
	if filter.EndCreatedDate != nil && usr.DateCreated.After(*filter.EndCreatedDate) {
		return false
	}
	return true
}

func pageBounds(total int, pg page.Page) (int, int) {
	rows := pg.RowsPerPage()
	if rows <= 0 {
		rows = total
	}
	number := pg.Number()
	if number <= 0 {
		number = 1
	}
	start := (number - 1) * rows
	if start > total {
		start = total
	}
	end := start + rows
	if end > total {
		end = total
	}
	return start, end
}
