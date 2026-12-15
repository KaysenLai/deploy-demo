package database

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dhax/go-base/auth/jwt"
	"github.com/dhax/go-base/auth/pwdless"
	"github.com/dhax/go-base/models"
)

// memoryStore is a process-local, concurrency-safe replacement for the
// original PostgreSQL repositories. It keeps the same store APIs while
// allowing the sample to run without any external database.
type memoryStore struct {
	mu            sync.RWMutex
	nextAccountID int
	nextTokenID   int
	nextProfileID int
	accounts      map[int]*pwdless.Account
	tokens        map[int]*jwt.Token
	profiles      map[int]*models.Profile
}

var defaultMemoryStore = newMemoryStore()

func newMemoryStore() *memoryStore {
	s := &memoryStore{
		nextAccountID: 1,
		nextTokenID:   1,
		nextProfileID: 1,
		accounts:      make(map[int]*pwdless.Account),
		tokens:        make(map[int]*jwt.Token),
		profiles:      make(map[int]*models.Profile),
	}
	now := time.Now()
	s.accounts[1] = &pwdless.Account{
		ID:        1,
		CreatedAt: now,
		UpdatedAt: now,
		Email:     "admin@example.com",
		Name:      "Admin",
		Active:    true,
		Roles:     []string{"admin"},
	}
	s.nextAccountID = 2
	return s
}

func cloneAccount(a *pwdless.Account) *pwdless.Account {
	if a == nil {
		return nil
	}
	c := *a
	if a.Roles != nil {
		c.Roles = append([]string(nil), a.Roles...)
	}
	if a.Token != nil {
		c.Token = append([]jwt.Token(nil), a.Token...)
	}
	return &c
}

func cloneToken(t *jwt.Token) *jwt.Token {
	if t == nil {
		return nil
	}
	c := *t
	return &c
}

func cloneProfile(p *models.Profile) *models.Profile {
	if p == nil {
		return nil
	}
	c := *p
	return &c
}

func (s *memoryStore) findAccountByEmailLocked(email string) *pwdless.Account {
	for _, a := range s.accounts {
		if strings.EqualFold(a.Email, email) {
			return a
		}
	}
	return nil
}

func (s *memoryStore) findTokenByValueLocked(token string) *jwt.Token {
	for _, t := range s.tokens {
		if t.Token == token {
			return t
		}
	}
	return nil
}

func (s *memoryStore) deleteAccountLocked(id int) {
	delete(s.accounts, id)
	for tokenID, t := range s.tokens {
		if t.AccountID == id {
			delete(s.tokens, tokenID)
		}
	}
	for profileID, p := range s.profiles {
		if p.AccountID == id {
			delete(s.profiles, profileID)
		}
	}
}

func (s *memoryStore) tokensForAccountLocked(accountID int) []jwt.Token {
	tokens := make([]jwt.Token, 0)
	for _, t := range s.tokens {
		if t.AccountID == accountID {
			tokens = append(tokens, *cloneToken(t))
		}
	}
	sort.Slice(tokens, func(i, j int) bool { return tokens[i].ID < tokens[j].ID })
	return tokens
}
