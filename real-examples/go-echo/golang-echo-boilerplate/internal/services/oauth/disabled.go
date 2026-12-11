package oauth

import (
	"context"
	"errors"
	"fmt"

	"github.com/coreos/go-oidc/v3/oidc"
)

// ErrOAuthDisabled is returned by DisabledVerifier when the sample runs without
// a configured Google OIDC client.
var ErrOAuthDisabled = errors.New("google oauth is disabled in this local sample")

// DisabledVerifier replaces the network call to the Google OIDC discovery
// document. It implements Verifier, so /google-oauth keeps working as a route
// and simply responds with a 400 error instead of reaching the internet.
type DisabledVerifier struct{}

var _ Verifier = DisabledVerifier{}

func (DisabledVerifier) Verify(_ context.Context, _ string) (*oidc.IDToken, error) {
	return nil, fmt.Errorf("verify id token: %w", ErrOAuthDisabled)
}
