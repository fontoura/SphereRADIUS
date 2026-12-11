package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestWriteStatusWithRadlets(t *testing.T) {
	var buf bytes.Buffer
	status := Status{
		System: SystemStatus{TotalRadlets: 1, HealthyRadlets: 1, RequestsTotal: 10, AcceptsTotal: 7, RejectsTotal: 3},
		Radlets: []Radlet{
			{ID: "r1", Healthy: true, UptimeSeconds: 125, RequestsTotal: 10, AcceptsTotal: 7, RejectsTotal: 3},
		},
	}
	if err := WriteStatus(&buf, status); err != nil {
		t.Fatalf("write: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "1 radlets, 1 healthy") {
		t.Errorf("missing summary line: %q", out)
	}
	if !strings.Contains(out, "RADLET ID") || !strings.Contains(out, "r1") {
		t.Errorf("missing table content: %q", out)
	}
	if !strings.Contains(out, "2m5s") {
		t.Errorf("uptime not formatted: %q", out)
	}
}

func TestWriteStatusNoRadlets(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteStatus(&buf, Status{}); err != nil {
		t.Fatalf("write: %v", err)
	}
	if !strings.Contains(buf.String(), "No radlets registered.") {
		t.Errorf("expected empty message, got %q", buf.String())
	}
}

func TestHealthyLabel(t *testing.T) {
	cases := []struct {
		radlet Radlet
		want   string
	}{
		{Radlet{Healthy: true}, "yes"},
		{Radlet{Healthy: false}, "no"},
		{Radlet{Healthy: true, Stale: true}, "stale"},
	}
	for _, c := range cases {
		if got := healthyLabel(c.radlet); got != c.want {
			t.Errorf("healthyLabel(%+v) = %q, want %q", c.radlet, got, c.want)
		}
	}
}

func TestFormatUptime(t *testing.T) {
	cases := map[int64]string{
		0:     "0s",
		45:    "45s",
		125:   "2m5s",
		3700:  "1h1m",
		90000: "1d1h",
	}
	for seconds, want := range cases {
		if got := formatUptime(seconds); got != want {
			t.Errorf("formatUptime(%d) = %q, want %q", seconds, got, want)
		}
	}
}
