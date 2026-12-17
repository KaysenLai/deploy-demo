package database

import (
	"database/sql"
	"errors"
	"net/url"
	"sort"
	"strconv"
	"time"

	"github.com/dhax/go-base/auth/pwdless"
	"github.com/dhax/go-base/models"
)

var (
	// ErrUniqueEmailConstraint provides error message for already registered email address.
	ErrUniqueEmailConstraint = errors.New("email already registered")
	// ErrBadParams could not parse params to filter
	ErrBadParams = errors.New("bad parameters")
)

// AdmAccountStore implements in-memory operations for account management by admin.
type AdmAccountStore struct {
	store *memoryStore
}

// NewAdmAccountStore returns an AdmAccountStore backed by the in-memory store.
func NewAdmAccountStore() *AdmAccountStore {
	return &AdmAccountStore{store: defaultMemoryStore}
}

// AccountFilter provides pagination and filtering options on accounts.
type AccountFilter struct {
	Limit  int
	Offset int
	Filter map[string]any
	Order  []string
}

// NewAccountFilter returns an AccountFilter with options parsed from request url values.
func NewAccountFilter(params any) (*AccountFilter, error) {
	v, ok := params.(url.Values)
	if !ok {
		return nil, ErrBadParams
	}
	f := &AccountFilter{
		Limit:  10,
		Offset: 0,
		Filter: make(map[string]any),
		Order:  v["order"],
	}
	if limit := v.Get("limit"); limit != "" {
		parsed, err := strconv.Atoi(limit)
		if err != nil {
			return nil, ErrBadParams
		}
		f.Limit = parsed
	}
	if offset := v.Get("offset"); offset != "" {
		parsed, err := strconv.Atoi(offset)
		if err != nil {
			return nil, ErrBadParams
		}
		f.Offset = parsed
	}
	for key, values := range v {
		if key != "limit" && key != "offset" && key != "order" && len(values) > 0 {
			f.Filter[key] = values[0]
		}
	}
	return f, nil
}

func matchesAccountFilter(a *pwdless.Account, filter map[string]any) bool {
	for key, raw := range filter {
		value := ""
		if s, ok := raw.(string); ok {
			value = s
		}
		switch key {
		case "email":
			if a.Email != value {
				return false
			}
		case "name":
			if a.Name != value {
				return false
			}
		case "active":
			if strconv.FormatBool(a.Active) != value {
				return false
			}
		case "id":
			if strconv.Itoa(a.ID) != value {
				return false
			}
		}
	}
	return true
}

// List applies a filter and returns paginated matching accounts and total count.
func (s *AdmAccountStore) List(f *AccountFilter) ([]pwdless.Account, int, error) {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	matched := make([]pwdless.Account, 0, len(s.store.accounts))
	for _, a := range s.store.accounts {
		if f != nil && !matchesAccountFilter(a, f.Filter) {
			continue
		}
		matched = append(matched, *cloneAccount(a))
	}
	sort.Slice(matched, func(i, j int) bool { return matched[i].ID < matched[j].ID })
	total := len(matched)
	limit, offset := 10, 0
	if f != nil {
		limit, offset = f.Limit, f.Offset
	}
	if offset > total {
		offset = total
	}
	end := offset + limit
	if limit < 0 || end > total {
		end = total
	}
	if limit < 0 {
		offset = total
	}
	if offset > end {
		offset = end
	}
	return matched[offset:end], total, nil
}

// Create creates a new account.
func (s *AdmAccountStore) Create(a *pwdless.Account) error {
	if err := a.Validate(); err != nil {
		return err
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	if s.store.findAccountByEmailLocked(a.Email) != nil {
		return ErrUniqueEmailConstraint
	}
	now := time.Now()
	a.ID = s.store.nextAccountID
	s.store.nextAccountID++
	if a.CreatedAt.IsZero() {
		a.CreatedAt = now
	}
	a.UpdatedAt = now
	s.store.accounts[a.ID] = cloneAccount(a)
	s.store.profiles[a.ID] = &models.Profile{
		ID:        s.store.nextProfileID,
		AccountID: a.ID,
		UpdatedAt: now,
		Theme:     "default",
	}
	s.store.nextProfileID++
	return nil
}

// Get account by ID.
func (s *AdmAccountStore) Get(id int) (*pwdless.Account, error) {
	s.store.mu.RLock()
	defer s.store.mu.RUnlock()
	a, ok := s.store.accounts[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	return cloneAccount(a), nil
}

// Update account.
func (s *AdmAccountStore) Update(a *pwdless.Account) error {
	if err := a.Validate(); err != nil {
		return err
	}
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	stored, ok := s.store.accounts[a.ID]
	if !ok {
		return sql.ErrNoRows
	}
	a.CreatedAt = stored.CreatedAt
	a.UpdatedAt = time.Now()
	a.Token = stored.Token
	s.store.accounts[a.ID] = cloneAccount(a)
	return nil
}

// Delete account.
func (s *AdmAccountStore) Delete(a *pwdless.Account) error {
	s.store.mu.Lock()
	defer s.store.mu.Unlock()
	if _, ok := s.store.accounts[a.ID]; !ok {
		return sql.ErrNoRows
	}
	s.store.deleteAccountLocked(a.ID)
	return nil
}
