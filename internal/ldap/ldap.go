// Package ldap implements an auth.Authenticator backed by an LDAP directory. It binds
// with a service account, searches for the user entry, then verifies the
// user's password with a bind.
package ldap

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	ldapv3 "github.com/go-ldap/ldap/v3"

	"github.com/fontoura/spheradius/internal/auth"
)

const (
	usernamePlaceholder = "{username}"
	dialTimeout         = 10 * time.Second
)

// Config holds the connection and search settings for an LDAP auth source.
type Config struct {
	Name         string
	URL          string
	BindDN       string
	BindPassword string
	BaseDN       string
	UserFilter   string
}

// Authenticator authenticates users against an LDAP directory.
type Authenticator struct {
	cfg  Config
	dial func(url string) (conn, error)
}

var _ auth.Authenticator = (*Authenticator)(nil)

type conn interface {
	Bind(username, password string) error
	Search(req *ldapv3.SearchRequest) (*ldapv3.SearchResult, error)
	Close() error
}

// New creates an LDAP auth source from the given config.
func New(cfg Config) (*Authenticator, error) {
	if strings.TrimSpace(cfg.Name) == "" {
		return nil, errors.New("ldap: name is required")
	}
	if !strings.Contains(cfg.UserFilter, usernamePlaceholder) {
		return nil, fmt.Errorf("ldap: user_filter must contain %s", usernamePlaceholder)
	}
	return &Authenticator{cfg: cfg, dial: dialLDAP}, nil
}

// Name returns the configured auth source name.
func (s *Authenticator) Name() string {
	return s.cfg.Name
}

// Authenticate verifies the user's credentials against LDAP. It fails closed:
// any connection or search error results in an error, and an empty password is
// treated as invalid credentials rather than an anonymous bind.
func (s *Authenticator) Authenticate(_ context.Context, username, password string) error {
	if username == "" || password == "" {
		return auth.ErrInvalidCredentials
	}

	c, err := s.dial(s.cfg.URL)
	if err != nil {
		return fmt.Errorf("ldap: connect to %q: %w", s.cfg.URL, err)
	}
	defer func() { _ = c.Close() }()

	if err := c.Bind(s.cfg.BindDN, s.cfg.BindPassword); err != nil {
		return fmt.Errorf("ldap: service bind failed: %w", err)
	}

	userDN, err := s.findUserDN(c, username)
	if err != nil {
		return err
	}

	if err := c.Bind(userDN, password); err != nil {
		if ldapv3.IsErrorWithCode(err, ldapv3.LDAPResultInvalidCredentials) {
			return auth.ErrInvalidCredentials
		}
		return fmt.Errorf("ldap: user bind failed: %w", err)
	}
	return nil
}

func (s *Authenticator) findUserDN(c conn, username string) (string, error) {
	filter := strings.ReplaceAll(s.cfg.UserFilter, usernamePlaceholder, ldapv3.EscapeFilter(username))
	req := ldapv3.NewSearchRequest(
		s.cfg.BaseDN,
		ldapv3.ScopeWholeSubtree,
		ldapv3.NeverDerefAliases,
		2, 0, false,
		filter,
		[]string{"dn"},
		nil,
	)

	result, err := c.Search(req)
	if err != nil {
		return "", fmt.Errorf("ldap: search failed: %w", err)
	}
	switch len(result.Entries) {
	case 0:
		return "", auth.ErrInvalidCredentials
	case 1:
		return result.Entries[0].DN, nil
	default:
		return "", fmt.Errorf("ldap: user filter matched %d entries, expected 1", len(result.Entries))
	}
}

func dialLDAP(url string) (conn, error) {
	c, err := ldapv3.DialURL(url, ldapv3.DialWithDialer(&net.Dialer{Timeout: dialTimeout}))
	if err != nil {
		return nil, err
	}
	return c, nil
}
