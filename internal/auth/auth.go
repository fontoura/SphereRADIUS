// Package auth defines the authentication source abstraction used by the Data
// Plane to verify user credentials.
package auth

import (
	"context"
	"errors"
)

// ErrInvalidCredentials indicates the username or password did not match. It
// is distinct from backend errors so callers can tell authentication failure
// apart from connection or configuration problems.
var ErrInvalidCredentials = errors.New("invalid credentials")

// Authenticator authenticates a username and password against a backend. In
// v0.1 the only implementation is LDAP.
type Authenticator interface {
	// Name returns the configured name of this auth source.
	Name() string

	// Authenticate verifies the given credentials. It returns nil on success,
	// ErrInvalidCredentials when the credentials are wrong, or another error
	// when the backend cannot be reached or is misconfigured.
	Authenticate(ctx context.Context, username, password string) error
}
