package dataplane

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/fontoura/spheradius/internal/api"
)

var (
	registerMaxBackoffVar  = 30 * time.Second
	registerBaseBackoffVar = 1 * time.Second
)

// RegisterWithRetry registers the radlet, retrying with exponential backoff
// until it succeeds or the context is cancelled. It returns the config from
// the register response, which the radlet uses as its initial active config.
func RegisterWithRetry(ctx context.Context, client ControlPlaneClient, boot Bootstrap, version, host string, logger *slog.Logger) (api.RadletConfig, error) {
	if logger == nil {
		logger = slog.Default()
	}
	req := api.RegisterRequest{
		RadletID:  boot.RadletID,
		Version:   version,
		Host:      host,
		StartTime: time.Now().UTC(),
	}

	backoff := registerBaseBackoffVar
	for attempt := 1; ; attempt++ {
		cfg, err := client.Register(ctx, req)
		if err == nil {
			logger.Info("registered with control plane",
				"radletId", boot.RadletID,
				"configVersion", cfg.Version,
				"attempt", attempt,
			)
			return cfg, nil
		}

		logger.Warn("register failed, will retry",
			"radletId", boot.RadletID,
			"attempt", attempt,
			"backoff", backoff.String(),
			"error", err,
		)

		select {
		case <-ctx.Done():
			return api.RadletConfig{}, ctx.Err()
		case <-time.After(backoff):
		}
		backoff = nextBackoff(backoff)
	}
}

func nextBackoff(current time.Duration) time.Duration {
	if current == 0 {
		return 0
	}
	next := current * 2
	if next > registerMaxBackoffVar {
		return registerMaxBackoffVar
	}
	return next
}

// Hostname returns the current host name, or "unknown" if it cannot be read.
func Hostname() string {
	name, err := os.Hostname()
	if err != nil {
		return "unknown"
	}
	return name
}
