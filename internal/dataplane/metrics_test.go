package dataplane

import (
	"testing"
	"time"

	"github.com/fontoura/spheradius/internal/radius"
)

func TestCollectorReadsCounters(t *testing.T) {
	counters := radius.NewCounters()
	counters.IncRequests()
	counters.IncRequests()
	counters.IncAccepts()
	counters.IncRejects()

	collector := NewCollector(counters)
	m := collector.Metrics()
	if m.RequestsTotal != 2 || m.AcceptsTotal != 1 || m.RejectsTotal != 1 {
		t.Errorf("unexpected counters: %+v", m)
	}
	if !m.Healthy {
		t.Error("collector should start healthy")
	}
}

func TestCollectorUptime(t *testing.T) {
	collector := NewCollector(radius.NewCounters())
	base := collector.startTime
	collector.now = func() time.Time { return base.Add(42 * time.Second) }

	if got := collector.Metrics().UptimeSeconds; got != 42 {
		t.Errorf("expected uptime 42, got %d", got)
	}
}

func TestCollectorHealthAndError(t *testing.T) {
	collector := NewCollector(radius.NewCounters())
	collector.SetHealthy(false)
	collector.SetLastError("ldap unreachable")

	m := collector.Metrics()
	if m.Healthy {
		t.Error("expected unhealthy after SetHealthy(false)")
	}
	if m.LastError != "ldap unreachable" {
		t.Errorf("unexpected last error: %q", m.LastError)
	}
}
