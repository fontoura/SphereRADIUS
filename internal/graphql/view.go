// Package graphql implements the read-only monitoring API served at /graphql.
package graphql

import (
	"time"

	"github.com/fontoura/spheradius/internal/control"
)

// RadletView is the read model exposed through the GraphQL API for a single
// radlet. It is derived from the registry and includes the server-side
// lastSeenAt and an effective healthy flag that accounts for staleness.
type RadletView struct {
	ID            string
	Healthy       bool
	Stale         bool
	LastSeenAt    time.Time
	Version       string
	UptimeSeconds int64
	RequestsTotal int64
	AcceptsTotal  int64
	RejectsTotal  int64
	LastError     string
}

// SystemStatusView is the aggregate health and counters across all radlets.
type SystemStatusView struct {
	TotalRadlets   int
	HealthyRadlets int
	StaleRadlets   int
	RequestsTotal  int64
	AcceptsTotal   int64
	RejectsTotal   int64
}

// Source provides radlet data to the GraphQL resolvers. The registry
// satisfies this through the adapter below.
type Source interface {
	Radlets() []RadletView
	Radlet(id string) (RadletView, bool)
	SystemStatus() SystemStatusView
}

// RegistrySource adapts a control.Registry to the Source interface, applying
// staleness rules when building the views.
type RegistrySource struct {
	registry *control.Registry
}

// NewRegistrySource wraps a registry so it can feed the GraphQL resolvers.
func NewRegistrySource(registry *control.Registry) *RegistrySource {
	return &RegistrySource{registry: registry}
}

func (s *RegistrySource) viewOf(radlet *control.Radlet) RadletView {
	stale := s.registry.IsStale(radlet)
	return RadletView{
		ID:            radlet.ID,
		Healthy:       radlet.Healthy && !stale,
		Stale:         stale,
		LastSeenAt:    radlet.LastSeenAt,
		Version:       radlet.Version,
		UptimeSeconds: radlet.UptimeSeconds,
		RequestsTotal: radlet.RequestsTotal,
		AcceptsTotal:  radlet.AcceptsTotal,
		RejectsTotal:  radlet.RejectsTotal,
		LastError:     radlet.LastError,
	}
}

// Radlets returns views for all known radlets.
func (s *RegistrySource) Radlets() []RadletView {
	radlets := s.registry.List()
	views := make([]RadletView, 0, len(radlets))
	for _, radlet := range radlets {
		views = append(views, s.viewOf(radlet))
	}
	return views
}

// Radlet returns the view for a single radlet by ID.
func (s *RegistrySource) Radlet(id string) (RadletView, bool) {
	radlet, ok := s.registry.Get(id)
	if !ok {
		return RadletView{}, false
	}
	return s.viewOf(radlet), true
}

// SystemStatus returns the aggregate counters and health across all radlets.
func (s *RegistrySource) SystemStatus() SystemStatusView {
	views := s.Radlets()
	status := SystemStatusView{TotalRadlets: len(views)}
	for _, v := range views {
		if v.Stale {
			status.StaleRadlets++
		}
		if v.Healthy {
			status.HealthyRadlets++
		}
		status.RequestsTotal += v.RequestsTotal
		status.AcceptsTotal += v.AcceptsTotal
		status.RejectsTotal += v.RejectsTotal
	}
	return status
}
