package config

import (
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Validate checks that all required fields are present and consistent. It
// returns the first error found so startup can fail fast with a clear message.
func (c *Config) Validate() error {
	if err := c.Server.validate(); err != nil {
		return err
	}

	if len(c.Auth) == 0 {
		return fmt.Errorf("auth: at least one auth source is required")
	}
	for name, source := range c.Auth {
		if err := source.validate(name); err != nil {
			return err
		}
	}

	if len(c.Radius) == 0 {
		return fmt.Errorf("radius: at least one deployment is required")
	}
	for name, deployment := range c.Radius {
		if err := deployment.validate(name, c.Auth); err != nil {
			return err
		}
	}

	return c.Status.validate()
}

func (s Server) validate() error {
	if strings.TrimSpace(s.Host) == "" {
		return fmt.Errorf("server.host is required")
	}
	if s.Port <= 0 || s.Port > 65535 {
		return fmt.Errorf("server.port must be between 1 and 65535, got %d", s.Port)
	}
	return nil
}

func (a AuthSource) validate(name string) error {
	if a.Type != AuthTypeLDAP {
		return fmt.Errorf("auth.%s.type %q is not supported, only %q is allowed in v0.1", name, a.Type, AuthTypeLDAP)
	}
	required := map[string]string{
		"url":                     a.URL,
		"bind_dn":                 a.BindDN,
		"base_dn":                 a.BaseDN,
		"user_filter":             a.UserFilter,
		"user_password_attribute": a.UserPasswordAttribute,
	}
	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("auth.%s.%s is required", name, field)
		}
	}
	if !strings.Contains(a.UserFilter, "{username}") {
		return fmt.Errorf("auth.%s.user_filter must contain the {username} placeholder", name)
	}
	if err := validateLDAPURL(a.URL); err != nil {
		return fmt.Errorf("auth.%s.url is invalid: %w", name, err)
	}
	return nil
}

func validateLDAPURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if u.Scheme != "ldap" && u.Scheme != "ldaps" {
		return fmt.Errorf("scheme must be ldap or ldaps, got %q", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("host is required")
	}
	return nil
}

func (d Deployment) validate(name string, sources map[string]AuthSource) error {
	if strings.TrimSpace(d.ListenIP) == "" {
		return fmt.Errorf("radius.%s.listen_ip is required", name)
	}
	if net.ParseIP(d.ListenIP) == nil {
		return fmt.Errorf("radius.%s.listen_ip %q is not a valid IP address", name, d.ListenIP)
	}
	if d.AuthPort <= 0 || d.AuthPort > 65535 {
		return fmt.Errorf("radius.%s.auth_port must be between 1 and 65535, got %d", name, d.AuthPort)
	}
	if strings.TrimSpace(d.SharedSecret) == "" {
		return fmt.Errorf("radius.%s.shared_secret is required", name)
	}
	if len(d.AuthSources) == 0 {
		return fmt.Errorf("radius.%s.auth_sources must list at least one auth source", name)
	}
	for _, ref := range d.AuthSources {
		if _, ok := sources[ref]; !ok {
			return fmt.Errorf("radius.%s.auth_sources references unknown auth source %q", name, ref)
		}
	}
	return nil
}

func (s Status) validate() error {
	if s.HeartbeatIntervalSeconds <= 0 {
		return fmt.Errorf("status.heartbeat_interval_seconds must be greater than 0")
	}
	if s.StaleAfterSeconds <= 0 {
		return fmt.Errorf("status.stale_after_seconds must be greater than 0")
	}
	if s.StaleAfterSeconds <= s.HeartbeatIntervalSeconds {
		return fmt.Errorf("status.stale_after_seconds must be greater than status.heartbeat_interval_seconds")
	}
	return nil
}
