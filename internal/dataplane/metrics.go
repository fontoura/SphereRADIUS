package dataplane

import (
	"sync"
	"time"

	"github.com/fontoura/spheradius/internal/radius"
)

// Collector gathers runtime metrics for heartbeat reporting. It reads request
// counters from the RADIUS layer and tracks uptime and the last error.
type Collector struct {
	counters  *radius.Counters
	startTime time.Time
	now       func() time.Time

	mu        sync.RWMutex
	healthy   bool
	lastError string
}

// NewCollector creates a collector backed by the given RADIUS counters. The
// radlet starts healthy with no last error.
func NewCollector(counters *radius.Counters) *Collector {
	return &Collector{
		counters:  counters,
		startTime: time.Now(),
		now:       time.Now,
		healthy:   true,
	}
}

// SetHealthy updates the health flag reported on the next heartbeat.
func (c *Collector) SetHealthy(healthy bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.healthy = healthy
}

// SetLastError records the most recent error message to report. An empty
// string clears it.
func (c *Collector) SetLastError(message string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastError = message
}

// Metrics returns the current metrics snapshot.
func (c *Collector) Metrics() Metrics {
	c.mu.RLock()
	healthy := c.healthy
	lastError := c.lastError
	c.mu.RUnlock()

	requests, accepts, rejects := c.counters.Snapshot()
	return Metrics{
		Healthy:       healthy,
		UptimeSeconds: int64(c.now().Sub(c.startTime).Seconds()),
		RequestsTotal: requests,
		AcceptsTotal:  accepts,
		RejectsTotal:  rejects,
		LastError:     lastError,
	}
}
