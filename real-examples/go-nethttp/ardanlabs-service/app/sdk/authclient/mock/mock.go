// Package mock provides an in-memory authclient.Authenticator that never
// calls an external auth service. It always authenticates as the seeded admin
// user and authorizes every request.
package mock

import (
	"context"
	"time"

	"github.com/ardanlabs/service/app/sdk/auth"
	"github.com/ardanlabs/service/app/sdk/authclient"
	"github.com/ardanlabs/service/business/sdk/memstore"
	"github.com/ardanlabs/service/business/types/role"
	"github.com/golang-jwt/jwt/v5"
)

// Authenticator is a mock authclient.Authenticator.
type Authenticator struct{}

var _ authclient.Authenticator = (*Authenticator)(nil)

// New creates a mock authenticator.
func New() *Authenticator {
	return &Authenticator{}
}

// Authenticate always succeeds as the seeded admin user.
func (a *Authenticator) Authenticate(ctx context.Context, authorization string) (authclient.AuthenticateResp, error) {
	now := time.Now().UTC()
	claims := auth.Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   memstore.AdminUserID.String(),
			Issuer:    "mock-auth",
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
		},
		Roles: role.ParseToString([]role.Role{role.Admin}),
	}

	return authclient.AuthenticateResp{
		UserID: memstore.AdminUserID,
		Claims: claims,
	}, nil
}

// Authorize always allows the request.
func (a *Authenticator) Authorize(ctx context.Context, auth authclient.Authorize) error {
	return nil
}

// Close implements authclient.Authenticator.
func (a *Authenticator) Close() error {
	return nil
}
