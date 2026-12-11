package config

import (
	"strings"
	"testing"
)

const validYAML = `
server:
  host: 0.0.0.0
  port: 8080

auth:
  auth1:
    type: ldap
    url: ldap://ldap:389
    bind_dn: cn=admin,dc=example,dc=org
    bind_password: admin
    base_dn: dc=example,dc=org
    user_filter: (uid={username})
    user_password_attribute: userPassword

radius:
  default_deployment:
    listen_ip: 0.0.0.0
    auth_port: 1812
    shared_secret: testing123
    auth_sources:
      - auth1

status:
  heartbeat_interval_seconds: 10
  stale_after_seconds: 30
`

func TestParseValid(t *testing.T) {
	cfg, err := Parse([]byte(validYAML))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("expected port 8080, got %d", cfg.Server.Port)
	}
	if got := cfg.Auth["auth1"].Type; got != AuthTypeLDAP {
		t.Errorf("expected auth type %q, got %q", AuthTypeLDAP, got)
	}
	dep := cfg.Radius["default_deployment"]
	if len(dep.AuthSources) != 1 || dep.AuthSources[0] != "auth1" {
		t.Errorf("unexpected auth_sources: %v", dep.AuthSources)
	}
}

func TestParseInvalid(t *testing.T) {
	cases := map[string]struct {
		mutate  func(*Config)
		wantSub string
	}{
		"missing server host": {
			mutate:  func(c *Config) { c.Server.Host = "" },
			wantSub: "server.host",
		},
		"bad port": {
			mutate:  func(c *Config) { c.Server.Port = 0 },
			wantSub: "server.port",
		},
		"unsupported auth type": {
			mutate: func(c *Config) {
				s := c.Auth["auth1"]
				s.Type = "sql"
				c.Auth["auth1"] = s
			},
			wantSub: "not supported",
		},
		"filter missing placeholder": {
			mutate: func(c *Config) {
				s := c.Auth["auth1"]
				s.UserFilter = "(uid=static)"
				c.Auth["auth1"] = s
			},
			wantSub: "{username}",
		},
		"invalid ldap url scheme": {
			mutate: func(c *Config) {
				s := c.Auth["auth1"]
				s.URL = "http://ldap:389"
				c.Auth["auth1"] = s
			},
			wantSub: "scheme must be ldap",
		},
		"invalid listen ip": {
			mutate: func(c *Config) {
				d := c.Radius["default_deployment"]
				d.ListenIP = "not-an-ip"
				c.Radius["default_deployment"] = d
			},
			wantSub: "not a valid IP",
		},
		"unknown auth source ref": {
			mutate: func(c *Config) {
				d := c.Radius["default_deployment"]
				d.AuthSources = []string{"missing"}
				c.Radius["default_deployment"] = d
			},
			wantSub: "unknown auth source",
		},
		"stale not greater than heartbeat": {
			mutate:  func(c *Config) { c.Status.StaleAfterSeconds = 5 },
			wantSub: "stale_after_seconds",
		},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			cfg, err := Parse([]byte(validYAML))
			if err != nil {
				t.Fatalf("base config should be valid: %v", err)
			}
			tc.mutate(cfg)
			err = cfg.Validate()
			if err == nil {
				t.Fatalf("expected validation error containing %q", tc.wantSub)
			}
			if !strings.Contains(err.Error(), tc.wantSub) {
				t.Errorf("error %q does not contain %q", err.Error(), tc.wantSub)
			}
		})
	}
}

func TestParseUnknownField(t *testing.T) {
	_, err := Parse([]byte(validYAML + "\nextra: value\n"))
	if err == nil {
		t.Fatal("expected error for unknown field")
	}
}

func TestFixedPaths(t *testing.T) {
	if APIBasePath != "/api/v1" {
		t.Errorf("unexpected API base path: %q", APIBasePath)
	}
	if GraphQLPath != "/graphql" {
		t.Errorf("unexpected GraphQL path: %q", GraphQLPath)
	}
}
