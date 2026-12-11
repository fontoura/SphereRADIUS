// Package config defines the Control Plane configuration model and its
// YAML loader with validation.
package config

const (
	// APIBasePath is the fixed base path for radlet management endpoints.
	APIBasePath = "/api/v1"

	// GraphQLPath is the fixed path for the monitoring GraphQL endpoint.
	GraphQLPath = "/graphql"

	// AuthTypeLDAP is the only authentication source type supported in v0.1.
	AuthTypeLDAP = "ldap"
)

// Config is the root Control Plane configuration loaded from YAML.
type Config struct {
	Server Server                `yaml:"server"`
	Auth   map[string]AuthSource `yaml:"auth"`
	Radius map[string]Deployment `yaml:"radius"`
	Status Status                `yaml:"status"`
}

// Server holds the HTTP server bind settings for the Control Plane.
type Server struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

// AuthSource describes a named authentication source. In v0.1 only the
// ldap type is supported.
type AuthSource struct {
	Type                  string `yaml:"type"`
	URL                   string `yaml:"url"`
	BindDN                string `yaml:"bind_dn"`
	BindPassword          string `yaml:"bind_password"`
	BaseDN                string `yaml:"base_dn"`
	UserFilter            string `yaml:"user_filter"`
	UserPasswordAttribute string `yaml:"user_password_attribute"`
}

// Deployment describes a RADIUS deployment with its own listener and the
// list of auth sources it uses for authentication.
type Deployment struct {
	ListenIP     string   `yaml:"listen_ip"`
	AuthPort     int      `yaml:"auth_port"`
	SharedSecret string   `yaml:"shared_secret"`
	AuthSources  []string `yaml:"auth_sources"`
}

// Status holds heartbeat and staleness timing settings.
type Status struct {
	HeartbeatIntervalSeconds int `yaml:"heartbeat_interval_seconds"`
	StaleAfterSeconds        int `yaml:"stale_after_seconds"`
}
