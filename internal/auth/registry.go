package auth

import "fmt"

// Authenticators is a set of configured authenticators keyed by their
// configured auth source name.
type Authenticators map[string]Authenticator

// Get returns the authenticator for the given auth source name.
func (a Authenticators) Get(name string) (Authenticator, bool) {
	authenticator, ok := a[name]
	return authenticator, ok
}

// Resolve returns the ordered list of authenticators for the given names,
// failing if any name is unknown.
func (a Authenticators) Resolve(names []string) ([]Authenticator, error) {
	resolved := make([]Authenticator, 0, len(names))
	for _, name := range names {
		authenticator, ok := a[name]
		if !ok {
			return nil, fmt.Errorf("auth: unknown auth source %q", name)
		}
		resolved = append(resolved, authenticator)
	}
	return resolved, nil
}
