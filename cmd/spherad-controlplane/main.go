// Command spherad-controlplane runs the Sphere RADIUS Control Plane: it loads
// YAML config, serves the radlet management API and the GraphQL monitoring API.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/fontoura/spheradius/internal/api"
	"github.com/fontoura/spheradius/internal/config"
	"github.com/fontoura/spheradius/internal/control"
	"github.com/fontoura/spheradius/internal/graphql"
)

// version is the Control Plane build version reported in startup logs.
const version = "0.1.0"

func main() {
	configPath := flag.String("config", "config.yaml", "path to the Control Plane YAML config file")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(*configPath, logger); err != nil {
		logger.Error("control plane exited with error", "error", err)
		os.Exit(1)
	}
}

func run(configPath string, logger *slog.Logger) error {
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	logger.Info("control plane starting",
		"version", version,
		"configSource", configPath,
		"configVersion", cfg.Version(),
	)

	staleAfter := time.Duration(cfg.Status.StaleAfterSeconds) * time.Second
	registry := control.NewRegistry(staleAfter)

	mux := http.NewServeMux()
	api.NewHandler(cfg, registry, logger).Register(mux)

	graphqlHandler, err := graphql.NewHandler(graphql.NewRegistrySource(registry), logger)
	if err != nil {
		return err
	}
	mux.Handle(config.GraphQLPath, graphqlHandler)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	addr := net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port))
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	serverErr := make(chan error, 1)
	go func() {
		logger.Info("http server listening", "addr", addr, "graphqlPath", config.GraphQLPath, "apiBasePath", config.APIBasePath)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case err := <-serverErr:
		return err
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return server.Shutdown(shutdownCtx)
}
