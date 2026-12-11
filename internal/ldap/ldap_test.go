package ldap

import (
	"context"
	"errors"
	"testing"

	ldapv3 "github.com/go-ldap/ldap/v3"

	"github.com/fontoura/spheradius/internal/auth"
)

type fakeConn struct {
	userDN       string
	searchResult *ldapv3.SearchResult
	searchErr    error
	binds        []bindCall
	bindErr      map[string]error
}

type bindCall struct {
	dn       string
	password string
}

func (f *fakeConn) Bind(username, password string) error {
	f.binds = append(f.binds, bindCall{dn: username, password: password})
	if err, ok := f.bindErr[username]; ok {
		return err
	}
	return nil
}

func (f *fakeConn) Search(*ldapv3.SearchRequest) (*ldapv3.SearchResult, error) {
	if f.searchErr != nil {
		return nil, f.searchErr
	}
	return f.searchResult, nil
}

func (f *fakeConn) Close() error { return nil }

func newAuthenticator(t *testing.T, fake *fakeConn) *Authenticator {
	t.Helper()
	src, err := New(Config{
		Name:         "auth1",
		URL:          "ldap://ldap:389",
		BindDN:       "cn=admin,dc=example,dc=org",
		BindPassword: "admin",
		BaseDN:       "dc=example,dc=org",
		UserFilter:   "(uid={username})",
	})
	if err != nil {
		t.Fatalf("new source: %v", err)
	}
	src.dial = func(string) (conn, error) { return fake, nil }
	return src
}

func searchWith(dn string) *ldapv3.SearchResult {
	return &ldapv3.SearchResult{Entries: []*ldapv3.Entry{{DN: dn}}}
}

func TestAuthenticateSuccess(t *testing.T) {
	fake := &fakeConn{searchResult: searchWith("uid=alice,dc=example,dc=org")}
	src := newAuthenticator(t, fake)

	if err := src.Authenticate(context.Background(), "alice", "secret"); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	if len(fake.binds) != 2 {
		t.Fatalf("expected service bind then user bind, got %d binds", len(fake.binds))
	}
	if fake.binds[1].dn != "uid=alice,dc=example,dc=org" || fake.binds[1].password != "secret" {
		t.Errorf("unexpected user bind: %+v", fake.binds[1])
	}
}

func TestAuthenticateWrongPassword(t *testing.T) {
	fake := &fakeConn{
		searchResult: searchWith("uid=alice,dc=example,dc=org"),
		bindErr: map[string]error{
			"uid=alice,dc=example,dc=org": ldapv3.NewError(ldapv3.LDAPResultInvalidCredentials, errors.New("bad creds")),
		},
	}
	src := newAuthenticator(t, fake)

	err := src.Authenticate(context.Background(), "alice", "wrong")
	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthenticateUserNotFound(t *testing.T) {
	fake := &fakeConn{searchResult: &ldapv3.SearchResult{}}
	src := newAuthenticator(t, fake)

	err := src.Authenticate(context.Background(), "ghost", "secret")
	if !errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("expected ErrInvalidCredentials, got %v", err)
	}
}

func TestAuthenticateEmptyCredentials(t *testing.T) {
	fake := &fakeConn{searchResult: searchWith("uid=alice,dc=example,dc=org")}
	src := newAuthenticator(t, fake)

	if !errors.Is(src.Authenticate(context.Background(), "", "secret"), auth.ErrInvalidCredentials) {
		t.Error("empty username should be invalid")
	}
	if !errors.Is(src.Authenticate(context.Background(), "alice", ""), auth.ErrInvalidCredentials) {
		t.Error("empty password should be invalid")
	}
	if len(fake.binds) != 0 {
		t.Error("should not bind when credentials are empty")
	}
}

func TestAuthenticateServiceBindFails(t *testing.T) {
	fake := &fakeConn{
		searchResult: searchWith("uid=alice,dc=example,dc=org"),
		bindErr:      map[string]error{"cn=admin,dc=example,dc=org": errors.New("server down")},
	}
	src := newAuthenticator(t, fake)

	err := src.Authenticate(context.Background(), "alice", "secret")
	if err == nil || errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("expected backend error, got %v", err)
	}
}

func TestAuthenticateMultipleMatches(t *testing.T) {
	fake := &fakeConn{searchResult: &ldapv3.SearchResult{Entries: []*ldapv3.Entry{{DN: "a"}, {DN: "b"}}}}
	src := newAuthenticator(t, fake)

	err := src.Authenticate(context.Background(), "alice", "secret")
	if err == nil || errors.Is(err, auth.ErrInvalidCredentials) {
		t.Fatalf("expected ambiguity error, got %v", err)
	}
}

func TestNewRequiresPlaceholder(t *testing.T) {
	_, err := New(Config{Name: "auth1", UserFilter: "(uid=static)"})
	if err == nil {
		t.Error("expected error for filter without placeholder")
	}
}
