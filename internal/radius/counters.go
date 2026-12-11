// Package radius implements the Data Plane RADIUS listener and Access-Request
// processing.
package radius

import "sync/atomic"

// Counters tracks request outcomes across all deployments for status
// reporting. All methods are safe for concurrent use.
type Counters struct {
	requests atomic.Int64
	accepts  atomic.Int64
	rejects  atomic.Int64
}

// NewCounters returns a zeroed counter set.
func NewCounters() *Counters {
	return &Counters{}
}

// IncRequests increments the total request count.
func (c *Counters) IncRequests() { c.requests.Add(1) }

// IncAccepts increments the Access-Accept count.
func (c *Counters) IncAccepts() { c.accepts.Add(1) }

// IncRejects increments the Access-Reject count.
func (c *Counters) IncRejects() { c.rejects.Add(1) }

// Snapshot returns the current counter values.
func (c *Counters) Snapshot() (requests, accepts, rejects int64) {
	return c.requests.Load(), c.accepts.Load(), c.rejects.Load()
}
