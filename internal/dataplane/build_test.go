package dataplane

import (
	"testing"

	"github.com/fontoura/spheradius/internal/api"
	"github.com/fontoura/spheradius/internal/config"
)

func TestBuildAuthenticators(t *testing.T) {
	cfg := api.RadletConfig{
		AuthSources: map[string]api.RadletAuthSource{
			"auth1": {
				Type:       config.AuthTypeLDAP,
				URL:        "ldap://ldap:389",
				BindDN:     "cn=admin,dc=example,dc=org",
				BaseDN:     "dc=example,dc=org",
				UserFilter: "(uid={username})",
			},
		},
	}
	authenticators, err := BuildAuthenticators(cfg)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if _, ok := authenticators.Get("auth1"); !ok {
		t.Error("expected auth1 authenticator")
	}
}

func TestBuildAuthenticatorsUnsupportedType(t *testing.T) {
	cfg := api.RadletConfig{
		AuthSources: map[string]api.RadletAuthSource{
			"auth1": {Type: "sql"},
		},
	}
	if _, err := BuildAuthenticators(cfg); err == nil {
		t.Fatal("expected error for unsupported auth type")
	}
}

func TestBuildAuthenticatorsInvalidConfig(t *testing.T) {
	cfg := api.RadletConfig{
		AuthSources: map[string]api.RadletAuthSource{
			"auth1": {Type: config.AuthTypeLDAP, UserFilter: "(uid=static)"},
		},
	}
	if _, err := BuildAuthenticators(cfg); err == nil {
		t.Fatal("expected error for filter without placeholder")
	}
}
