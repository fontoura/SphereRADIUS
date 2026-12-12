// Package integration contains cross-package tests that exercise the Control
// Plane HTTP stack end to end: config loading, the radlet REST API, and the
// GraphQL monitoring API together.
package integration

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/fontoura/spheradius/internal/api"
	"github.com/fontoura/spheradius/internal/cli"
	"github.com/fontoura/spheradius/internal/config"
	"github.com/fontoura/spheradius/internal/control"
	"github.com/fontoura/spheradius/internal/dataplane"
	"github.com/fontoura/spheradius/internal/graphql"
)

const sampleConfig = `
server:
  host: 0.0.0.0
  port: 8080

auth:
  auth1:
    type: ldap
    url: ldap://ldap:389
    bind_dn: cn=admin,dc=example,dc=org
    bind_password: admin
    base_dn: dc=example,dc=org
    user_filter: (uid={username})
    user_password_attribute: userPassword

radius:
  default_deployment:
    listen_ip: 0.0.0.0
    auth_port: 1812
    shared_secret: testing123
    auth_sources:
      - auth1

status:
  heartbeat_interval_seconds: 10
  stale_after_seconds: 30
`

func newControlPlane(t *testing.T) (*httptest.Server, *control.Registry) {
	t.Helper()
	cfg, err := config.Parse([]byte(sampleConfig))
	if err != nil {
		t.Fatalf("parse config: %v", err)
	}
	registry := control.NewRegistry(time.Duration(cfg.Status.StaleAfterSeconds) * time.Second)

	mux := http.NewServeMux()
	api.NewHandler(cfg, registry, nil).Register(mux)
	gqlHandler, err := graphql.NewHandler(graphql.NewRegistrySource(registry), nil)
	if err != nil {
		t.Fatalf("graphql handler: %v", err)
	}
	mux.Handle(config.GraphQLPath, gqlHandler)

	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, registry
}

func TestRegisterStatusAndQuery(t *testing.T) {
	srv, _ := newControlPlane(t)
	ctx := context.Background()

	client := dataplane.NewHTTPControlPlaneClient(srv.URL, "", srv.Client())

	radletCfg, err := client.Register(ctx, api.RegisterRequest{
		RadletID: "radlet-1",
		Version:  "0.1.0",
		Host:     "host-1",
	})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if _, ok := radletCfg.Deployments["default_deployment"]; !ok {
		t.Fatal("expected default_deployment in pulled config")
	}
	if _, ok := radletCfg.AuthSources["auth1"]; !ok {
		t.Fatal("expected auth1 auth source in pulled config")
	}

	err = client.SendStatus(ctx, "radlet-1", api.StatusRequest{
		Healthy:       true,
		UptimeSeconds: 12,
		RequestsTotal: 5,
		AcceptsTotal:  4,
		RejectsTotal:  1,
	})
	if err != nil {
		t.Fatalf("send status: %v", err)
	}

	statusClient := cli.NewStatusClient(srv.URL+config.GraphQLPath, srv.Client())
	status, err := statusClient.FetchStatus(ctx)
	if err != nil {
		t.Fatalf("fetch status: %v", err)
	}

	if status.System.TotalRadlets != 1 || status.System.HealthyRadlets != 1 {
		t.Errorf("unexpected system status: %+v", status.System)
	}
	if status.System.RequestsTotal != 5 || status.System.AcceptsTotal != 4 || status.System.RejectsTotal != 1 {
		t.Errorf("unexpected aggregate counters: %+v", status.System)
	}
	if len(status.Radlets) != 1 {
		t.Fatalf("expected 1 radlet, got %d", len(status.Radlets))
	}
	r := status.Radlets[0]
	if r.ID != "radlet-1" || !r.Healthy || r.Version != "0.1.0" {
		t.Errorf("unexpected radlet view: %+v", r)
	}
	if r.RequestsTotal != 5 || r.AcceptsTotal != 4 || r.RejectsTotal != 1 {
		t.Errorf("unexpected radlet counters: %+v", r)
	}
	if r.LastSeenAt == "" {
		t.Error("expected server-derived lastSeenAt")
	}
}

func TestStatusForUnknownRadletFails(t *testing.T) {
	srv, _ := newControlPlane(t)
	client := dataplane.NewHTTPControlPlaneClient(srv.URL, "", srv.Client())

	err := client.SendStatus(context.Background(), "ghost", api.StatusRequest{Healthy: true})
	if err == nil {
		t.Fatal("expected error sending status for unregistered radlet")
	}
}

func TestConfigRefetchMatchesRegister(t *testing.T) {
	srv, _ := newControlPlane(t)
	client := dataplane.NewHTTPControlPlaneClient(srv.URL, "", srv.Client())
	ctx := context.Background()

	registered, err := client.Register(ctx, api.RegisterRequest{RadletID: "radlet-1"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	refetched, err := client.FetchConfig(ctx, "radlet-1")
	if err != nil {
		t.Fatalf("fetch config: %v", err)
	}
	if registered.Version != refetched.Version {
		t.Errorf("config version changed between register (%s) and refetch (%s)", registered.Version, refetched.Version)
	}
}
