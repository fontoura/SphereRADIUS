// Package api implements the Control Plane HTTP/JSON endpoints used by radlets.
package api

import (
	"time"

	"github.com/fontoura/spheradius/internal/config"
)

// RadletConfig is the effective configuration payload the Control Plane sends
// to a radlet. It is intentionally separate from the YAML config model so the
// wire format and the on-disk format can evolve independently.
type RadletConfig struct {
	Version                  string                      `json:"version"`
	HeartbeatIntervalSeconds int                         `json:"heartbeatIntervalSeconds"`
	Deployments              map[string]RadletDeployment `json:"deployments"`
	AuthSources              map[string]RadletAuthSource `json:"authSources"`
}

// RadletDeployment is the wire representation of a RADIUS deployment.
type RadletDeployment struct {
	ListenIP     string   `json:"listenIp"`
	AuthPort     int      `json:"authPort"`
	SharedSecret string   `json:"sharedSecret"`
	AuthSources  []string `json:"authSources"`
}

// RadletAuthSource is the wire representation of an authentication source.
type RadletAuthSource struct {
	Type                  string `json:"type"`
	URL                   string `json:"url"`
	BindDN                string `json:"bindDn"`
	BindPassword          string `json:"bindPassword"`
	BaseDN                string `json:"baseDn"`
	UserFilter            string `json:"userFilter"`
	UserPasswordAttribute string `json:"userPasswordAttribute"`
}

// radletConfigFromConfig maps the loaded YAML config into the API wire payload.
func radletConfigFromConfig(cfg *config.Config) RadletConfig {
	deployments := make(map[string]RadletDeployment, len(cfg.Radius))
	for name, dep := range cfg.Radius {
		deployments[name] = RadletDeployment{
			ListenIP:     dep.ListenIP,
			AuthPort:     dep.AuthPort,
			SharedSecret: dep.SharedSecret,
			AuthSources:  dep.AuthSources,
		}
	}
	authSources := make(map[string]RadletAuthSource, len(cfg.Auth))
	for name, src := range cfg.Auth {
		authSources[name] = RadletAuthSource{
			Type:                  src.Type,
			URL:                   src.URL,
			BindDN:                src.BindDN,
			BindPassword:          src.BindPassword,
			BaseDN:                src.BaseDN,
			UserFilter:            src.UserFilter,
			UserPasswordAttribute: src.UserPasswordAttribute,
		}
	}
	return RadletConfig{
		Version:                  cfg.Version(),
		HeartbeatIntervalSeconds: cfg.Status.HeartbeatIntervalSeconds,
		Deployments:              deployments,
		AuthSources:              authSources,
	}
}

// RegisterRequest is the body a radlet sends to register or refresh itself.
type RegisterRequest struct {
	RadletID  string    `json:"radletId"`
	Version   string    `json:"version"`
	Host      string    `json:"host"`
	StartTime time.Time `json:"startTime"`
}

// RegisterResponse returns the current config version and effective config so
// the radlet can start without a separate config call.
type RegisterResponse struct {
	RadletID string       `json:"radletId"`
	Config   RadletConfig `json:"config"`
}

// ConfigResponse returns the effective config for a radlet on re-sync.
type ConfigResponse struct {
	RadletID string       `json:"radletId"`
	Config   RadletConfig `json:"config"`
}

// StatusRequest carries heartbeat and runtime metrics from a radlet.
type StatusRequest struct {
	Healthy       bool   `json:"healthy"`
	UptimeSeconds int64  `json:"uptimeSeconds"`
	RequestsTotal int64  `json:"requestsTotal"`
	AcceptsTotal  int64  `json:"acceptsTotal"`
	RejectsTotal  int64  `json:"rejectsTotal"`
	LastError     string `json:"lastError"`
}

// StatusResponse acknowledges a status update.
type StatusResponse struct {
	Accepted bool `json:"accepted"`
}

// ErrorResponse is the standard JSON error body.
type ErrorResponse struct {
	Error string `json:"error"`
}
