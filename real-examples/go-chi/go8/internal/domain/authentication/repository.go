package authentication

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/gmhafiz/scs/v2"

	"codeberg.org/gmhafiz/go8/ent/gen"
)

type repo struct {
	ent     *gen.Client
	db      *sql.DB
	session *scs.SessionManager

	mu       sync.Mutex
	nextID   uint64
	users    map[uint64]*gen.User
	loggedIn map[uint64]bool
}

var (
	ErrEmailNotAvailable = errors.New("email is not available")
	ErrNotLoggedIn       = errors.New("you are not logged in yet")
)

type Repo interface {
	Register(ctx context.Context, firstName, lastName, email, hashedPassword string) error
	Login(ctx context.Context, req LoginRequest) (*gen.User, bool, error)
	Logout(ctx context.Context, userID uint64) (bool, error)
	Csrf(ctx context.Context) (string, error)
}

func (r *repo) Register(ctx context.Context, firstName, lastName, email, hashedPassword string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, u := range r.users {
		if strings.EqualFold(u.Email, email) {
			return ErrEmailNotAvailable
		}
	}
	id := r.nextID
	r.nextID++
	r.users[id] = &gen.User{
		ID:        id,
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
		Password:  hashedPassword,
	}
	_ = ctx
	return nil
}

func (r *repo) Login(_ context.Context, req LoginRequest) (*gen.User, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var found *gen.User
	for _, u := range r.users {
		if strings.EqualFold(u.Email, req.Email) {
			found = u
			break
		}
	}
	if found == nil {
		return nil, false, errors.New("user not found")
	}
	match, err := argon2id.ComparePasswordAndHash(req.Password, found.Password)
	if err != nil {
		return nil, false, errors.New("wrong password is provided")
	}
	if match {
		r.loggedIn[found.ID] = true
	}
	copied := *found
	return &copied, match, nil
}

func (r *repo) Logout(_ context.Context, userID uint64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.loggedIn[userID] {
		return false, ErrNotLoggedIn
	}
	delete(r.loggedIn, userID)
	return true, nil
}

func (r *repo) Csrf(ctx context.Context) (string, error) {
	token, err := generateToken()
	if err != nil {
		return "", err
	}
	if r.session == nil || r.session.CtxStore == nil {
		return token, nil
	}
	err = r.session.CtxStore.CommitCtx(ctx, token, []byte("csrf_token"), time.Now().Add(r.session.Lifetime))
	if err != nil {
		return "", err
	}
	return token, nil
}

func NewRepo(ent *gen.Client, db *sql.DB, manager *scs.SessionManager) *repo {
	return &repo{
		ent:      ent,
		db:       db,
		session:  manager,
		nextID:   1,
		users:    make(map[uint64]*gen.User),
		loggedIn: make(map[uint64]bool),
	}
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
