// Package control holds Control Plane runtime state, including the in-memory
// radlet registry and staleness tracking.
package control

import (
	"sort"
	"sync"
	"time"
)

// Radlet holds the registration details and most recent runtime status of a
// single Data Plane instance.
type Radlet struct {
	ID            string
	Version       string
	Host          string
	StartTime     time.Time
	RegisteredAt  time.Time
	LastSeenAt    time.Time
	Healthy       bool
	UptimeSeconds int64
	RequestsTotal int64
	AcceptsTotal  int64
	RejectsTotal  int64
	LastError     string
}

// Registration carries the fields a radlet sends when it registers.
type Registration struct {
	RadletID  string
	Version   string
	Host      string
	StartTime time.Time
}

// StatusUpdate carries the runtime metrics a radlet reports on each heartbeat.
type StatusUpdate struct {
	Healthy       bool
	UptimeSeconds int64
	RequestsTotal int64
	AcceptsTotal  int64
	RejectsTotal  int64
	LastError     string
}

// Registry is a concurrency-safe in-memory store of radlet records. A radlet
// is considered stale when its last heartbeat is older than staleAfter.
type Registry struct {
	mu         sync.RWMutex
	radlets    map[string]*Radlet
	staleAfter time.Duration
	now        func() time.Time
}

// NewRegistry creates an empty registry using staleAfter as the heartbeat
// freshness window.
func NewRegistry(staleAfter time.Duration) *Registry {
	return &Registry{
		radlets:    make(map[string]*Radlet),
		staleAfter: staleAfter,
		now:        time.Now,
	}
}

// SetClock overrides the time source used for registration, heartbeats, and
// staleness checks. It is intended for tests.
func (r *Registry) SetClock(now func() time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.now = now
}

// Register adds a new radlet or refreshes an existing one. The last-seen time
// is set to the current time.
func (r *Registry) Register(reg Registration) *Radlet {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := r.now()
	radlet, ok := r.radlets[reg.RadletID]
	if !ok {
		radlet = &Radlet{ID: reg.RadletID}
		r.radlets[reg.RadletID] = radlet
	}
	radlet.Version = reg.Version
	radlet.Host = reg.Host
	radlet.StartTime = reg.StartTime
	radlet.RegisteredAt = now
	radlet.LastSeenAt = now
	radlet.Healthy = true

	return cloneRadlet(radlet)
}

// UpdateStatus records a heartbeat and runtime metrics for the given radlet.
// It returns false if the radlet is not registered.
func (r *Registry) UpdateStatus(id string, update StatusUpdate) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	radlet, ok := r.radlets[id]
	if !ok {
		return false
	}
	radlet.LastSeenAt = r.now()
	radlet.Healthy = update.Healthy
	radlet.UptimeSeconds = update.UptimeSeconds
	radlet.RequestsTotal = update.RequestsTotal
	radlet.AcceptsTotal = update.AcceptsTotal
	radlet.RejectsTotal = update.RejectsTotal
	radlet.LastError = update.LastError

	return true
}

// Get returns a copy of a single radlet record and whether it was found.
func (r *Registry) Get(id string) (*Radlet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	radlet, ok := r.radlets[id]
	if !ok {
		return nil, false
	}
	return cloneRadlet(radlet), true
}

// List returns copies of all radlet records sorted by ID.
func (r *Registry) List() []*Radlet {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make([]*Radlet, 0, len(r.radlets))
	for _, radlet := range r.radlets {
		result = append(result, cloneRadlet(radlet))
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result
}

// IsStale reports whether the radlet's last heartbeat is older than the
// configured staleness window.
func (r *Registry) IsStale(radlet *Radlet) bool {
	return r.now().Sub(radlet.LastSeenAt) > r.staleAfter
}

func cloneRadlet(radlet *Radlet) *Radlet {
	copied := *radlet
	return &copied
}
