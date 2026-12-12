package dataplane

import (
	"fmt"

	"github.com/fontoura/spheradius/internal/api"
	"github.com/fontoura/spheradius/internal/auth"
	"github.com/fontoura/spheradius/internal/config"
	"github.com/fontoura/spheradius/internal/ldap"
)

// BuildAuthenticators creates an authenticator for each auth source in the
// radlet config. Only the ldap type is supported in v0.1.
func BuildAuthenticators(cfg api.RadletConfig) (auth.Authenticators, error) {
	authenticators := make(auth.Authenticators, len(cfg.AuthSources))
	for name, source := range cfg.AuthSources {
		if source.Type != config.AuthTypeLDAP {
			return nil, fmt.Errorf("auth source %q has unsupported type %q", name, source.Type)
		}
		authenticator, err := ldap.New(ldap.Config{
			Name:         name,
			URL:          source.URL,
			BindDN:       source.BindDN,
			BindPassword: source.BindPassword,
			BaseDN:       source.BaseDN,
			UserFilter:   source.UserFilter,
		})
		if err != nil {
			return nil, fmt.Errorf("build auth source %q: %w", name, err)
		}
		authenticators[name] = authenticator
	}
	return authenticators, nil
}
