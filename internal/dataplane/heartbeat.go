package dataplane

import (
	"context"
	"log/slog"
	"time"

	"github.com/fontoura/spheradius/internal/api"
)

// MetricsProvider supplies the runtime metrics reported on each heartbeat.
type MetricsProvider interface {
	// Metrics returns the current health and counter snapshot for the radlet.
	Metrics() Metrics
}

// Metrics is a point-in-time snapshot of radlet health and counters.
type Metrics struct {
	Healthy       bool
	UptimeSeconds int64
	RequestsTotal int64
	AcceptsTotal  int64
	RejectsTotal  int64
	LastError     string
}

// HeartbeatLoop periodically reports status to the Control Plane until the
// context is cancelled. Failed status updates are logged and retried on the
// next tick so a brief Control Plane outage does not stop the radlet.
type HeartbeatLoop struct {
	client   ControlPlaneClient
	radletID string
	interval time.Duration
	metrics  MetricsProvider
	logger   *slog.Logger
}

// NewHeartbeatLoop creates a heartbeat loop. If interval is not positive it
// defaults to 10 seconds. If logger is nil a default logger is used.
func NewHeartbeatLoop(client ControlPlaneClient, radletID string, interval time.Duration, metrics MetricsProvider, logger *slog.Logger) *HeartbeatLoop {
	if interval <= 0 {
		interval = 10 * time.Second
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &HeartbeatLoop{
		client:   client,
		radletID: radletID,
		interval: interval,
		metrics:  metrics,
		logger:   logger,
	}
}

// Run sends an immediate status update, then one on every interval tick until
// the context is cancelled.
func (h *HeartbeatLoop) Run(ctx context.Context) {
	ticker := time.NewTicker(h.interval)
	defer ticker.Stop()

	h.send(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.send(ctx)
		}
	}
}

func (h *HeartbeatLoop) send(ctx context.Context) {
	m := h.metrics.Metrics()
	err := h.client.SendStatus(ctx, h.radletID, api.StatusRequest{
		Healthy:       m.Healthy,
		UptimeSeconds: m.UptimeSeconds,
		RequestsTotal: m.RequestsTotal,
		AcceptsTotal:  m.AcceptsTotal,
		RejectsTotal:  m.RejectsTotal,
		LastError:     m.LastError,
	})
	if err != nil {
		h.logger.Warn("heartbeat failed, will retry next tick",
			"radletId", h.radletID,
			"error", err,
		)
		return
	}
	h.logger.Debug("heartbeat sent",
		"radletId", h.radletID,
		"requestsTotal", m.RequestsTotal,
	)
}
