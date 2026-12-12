// Command spherad-dataplane runs a Sphere RADIUS radlet: it registers with the
// Control Plane, pulls config, serves RADIUS, and reports status.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/fontoura/spheradius/internal/dataplane"
	"github.com/fontoura/spheradius/internal/radius"
)

// version is the radlet build version reported to the Control Plane.
const version = "0.1.0"

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("dataplane exited with error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	boot, err := dataplane.LoadBootstrap()
	if err != nil {
		return err
	}
	host := dataplane.Hostname()
	logger.Info("dataplane starting",
		"version", version,
		"radletId", boot.RadletID,
		"controlPlaneUrl", boot.ControlPlaneURL,
		"host", host,
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client := dataplane.NewHTTPControlPlaneClient(boot.ControlPlaneURL, boot.ControlPlaneToken, nil)

	radletCfg, err := dataplane.RegisterWithRetry(ctx, client, boot, version, host, logger)
	if err != nil {
		return err
	}

	authenticators, err := dataplane.BuildAuthenticators(radletCfg)
	if err != nil {
		return err
	}

	counters := radius.NewCounters()
	servers := make([]*radius.Server, 0, len(radletCfg.Deployments))
	for name, deployment := range radletCfg.Deployments {
		sources, err := authenticators.Resolve(deployment.AuthSources)
		if err != nil {
			return err
		}
		servers = append(servers, radius.NewServer(radius.DeploymentConfig{
			Name:           name,
			ListenIP:       deployment.ListenIP,
			AuthPort:       deployment.AuthPort,
			SharedSecret:   deployment.SharedSecret,
			Authenticators: sources,
		}, counters, logger))
	}

	var wg sync.WaitGroup
	for _, server := range servers {
		wg.Add(1)
		go func(s *radius.Server) {
			defer wg.Done()
			if err := s.ListenAndServe(); err != nil {
				logger.Error("radius server stopped", "error", err)
				stop()
			}
		}(server)
	}

	collector := dataplane.NewCollector(counters)
	heartbeatInterval := time.Duration(radletCfg.HeartbeatIntervalSeconds) * time.Second
	heartbeat := dataplane.NewHeartbeatLoop(client, boot.RadletID, heartbeatInterval, collector, logger)
	go heartbeat.Run(ctx)

	<-ctx.Done()
	logger.Info("shutdown signal received")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, server := range servers {
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("radius shutdown error", "error", err)
		}
	}
	wg.Wait()
	return nil
}
