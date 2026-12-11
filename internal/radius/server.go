package radius

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strconv"

	radiuslib "layeh.com/radius"

	"github.com/fontoura/spheradius/internal/auth"
)

// DeploymentConfig describes one RADIUS deployment the Data Plane serves.
type DeploymentConfig struct {
	Name           string
	ListenIP       string
	AuthPort       int
	SharedSecret   string
	Authenticators []auth.Authenticator
}

// Server runs a single RADIUS deployment listener.
type Server struct {
	cfg      DeploymentConfig
	counters *Counters
	logger   *slog.Logger
	server   *radiuslib.PacketServer
}

// NewServer builds a RADIUS server for the given deployment. Counters are
// shared so request totals aggregate across deployments.
func NewServer(cfg DeploymentConfig, counters *Counters, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.Default()
	}
	handler := &authHandler{
		deployment:     cfg.Name,
		authenticators: cfg.Authenticators,
		counters:       counters,
		logger:         logger,
	}
	return &Server{
		cfg:      cfg,
		counters: counters,
		logger:   logger,
		server: &radiuslib.PacketServer{
			Addr:         net.JoinHostPort(cfg.ListenIP, strconv.Itoa(cfg.AuthPort)),
			Network:      "udp",
			SecretSource: radiuslib.StaticSecretSource([]byte(cfg.SharedSecret)),
			Handler:      handler,
		},
	}
}

// ListenAndServe starts the UDP listener and blocks until the server is shut
// down or an error occurs.
func (s *Server) ListenAndServe() error {
	s.logger.Info("starting RADIUS listener",
		"deployment", s.cfg.Name,
		"addr", s.server.Addr,
	)
	if err := s.server.ListenAndServe(); err != nil {
		return fmt.Errorf("radius deployment %q: %w", s.cfg.Name, err)
	}
	return nil
}

// Shutdown gracefully stops the listener.
func (s *Server) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
