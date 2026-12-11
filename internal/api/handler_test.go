package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/fontoura/spheradius/internal/config"
	"github.com/fontoura/spheradius/internal/control"
)

func testConfig() *config.Config {
	cfg := &config.Config{
		Server: config.Server{Host: "0.0.0.0", Port: 8080},
		Auth: map[string]config.AuthSource{
			"auth1": {
				Type:                  config.AuthTypeLDAP,
				URL:                   "ldap://ldap:389",
				BindDN:                "cn=admin,dc=example,dc=org",
				BaseDN:                "dc=example,dc=org",
				UserFilter:            "(uid={username})",
				UserPasswordAttribute: "userPassword",
			},
		},
		Radius: map[string]config.Deployment{
			"default": {
				ListenIP:     "0.0.0.0",
				AuthPort:     1812,
				SharedSecret: "testing123",
				AuthSources:  []string{"auth1"},
			},
		},
		Status: config.Status{HeartbeatIntervalSeconds: 10, StaleAfterSeconds: 30},
	}
	if err := cfg.Validate(); err != nil {
		panic(err)
	}
	return cfg
}

func newTestServer() (*httptest.Server, *control.Registry) {
	cfg := testConfig()
	registry := control.NewRegistry(30 * time.Second)
	mux := http.NewServeMux()
	NewHandler(cfg, registry, nil).Register(mux)
	return httptest.NewServer(mux), registry
}

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(data))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	return resp
}

func TestRegisterReturnsConfig(t *testing.T) {
	srv, registry := newTestServer()
	defer srv.Close()

	resp := postJSON(t, srv.URL+config.APIBasePath+"/radlets/register", RegisterRequest{
		RadletID: "r1",
		Version:  "0.1",
		Host:     "host1",
	})
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var out RegisterResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Config.Version == "" {
		t.Error("expected config version in response")
	}
	if _, ok := out.Config.Deployments["default"]; !ok {
		t.Error("expected default deployment in config")
	}
	if _, ok := registry.Get("r1"); !ok {
		t.Error("radlet should be registered")
	}
}

func TestRegisterRequiresID(t *testing.T) {
	srv, _ := newTestServer()
	defer srv.Close()

	resp := postJSON(t, srv.URL+config.APIBasePath+"/radlets/register", RegisterRequest{})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestConfigRequiresRegistration(t *testing.T) {
	srv, _ := newTestServer()
	defer srv.Close()

	resp, err := http.Get(srv.URL + config.APIBasePath + "/radlets/unknown/config")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestConfigAfterRegister(t *testing.T) {
	srv, _ := newTestServer()
	defer srv.Close()

	postJSON(t, srv.URL+config.APIBasePath+"/radlets/register", RegisterRequest{RadletID: "r1"}).Body.Close()

	resp, err := http.Get(srv.URL + config.APIBasePath + "/radlets/r1/config")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}

func TestStatusUpdate(t *testing.T) {
	srv, registry := newTestServer()
	defer srv.Close()

	postJSON(t, srv.URL+config.APIBasePath+"/radlets/register", RegisterRequest{RadletID: "r1"}).Body.Close()

	resp := postJSON(t, srv.URL+config.APIBasePath+"/radlets/r1/status", StatusRequest{
		Healthy:       true,
		RequestsTotal: 5,
		AcceptsTotal:  4,
		RejectsTotal:  1,
	})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	got, _ := registry.Get("r1")
	if got.RequestsTotal != 5 || got.AcceptsTotal != 4 || got.RejectsTotal != 1 {
		t.Errorf("counters not stored: %+v", got)
	}
}

func TestStatusUnknownRadlet(t *testing.T) {
	srv, _ := newTestServer()
	defer srv.Close()

	resp := postJSON(t, srv.URL+config.APIBasePath+"/radlets/missing/status", StatusRequest{Healthy: true})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", resp.StatusCode)
	}
}

func TestRegisterRejectsUnknownFields(t *testing.T) {
	srv, _ := newTestServer()
	defer srv.Close()

	resp, err := http.Post(
		srv.URL+config.APIBasePath+"/radlets/register",
		"application/json",
		bytes.NewReader([]byte(`{"radletId":"r1","bogus":true}`)),
	)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}
