package dataplane

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/fontoura/spheradius/internal/api"
	"github.com/fontoura/spheradius/internal/config"
)

func TestClientRegisterSendsToken(t *testing.T) {
	var gotAuth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if r.URL.Path != config.APIBasePath+"/radlets/register" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(api.RegisterResponse{
			RadletID: "r1",
			Config:   api.RadletConfig{Version: "v1"},
		})
	}))
	defer srv.Close()

	client := NewHTTPControlPlaneClient(srv.URL, "token123", srv.Client())
	cfg, err := client.Register(context.Background(), api.RegisterRequest{RadletID: "r1"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if cfg.Version != "v1" {
		t.Errorf("unexpected config version: %q", cfg.Version)
	}
	if gotAuth != "Bearer token123" {
		t.Errorf("expected bearer token header, got %q", gotAuth)
	}
}

func TestClientFetchConfig(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != config.APIBasePath+"/radlets/r1/config" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(api.ConfigResponse{RadletID: "r1", Config: api.RadletConfig{Version: "v2"}})
	}))
	defer srv.Close()

	client := NewHTTPControlPlaneClient(srv.URL, "", srv.Client())
	cfg, err := client.FetchConfig(context.Background(), "r1")
	if err != nil {
		t.Fatalf("fetch config: %v", err)
	}
	if cfg.Version != "v2" {
		t.Errorf("unexpected version: %q", cfg.Version)
	}
}

func TestClientSendStatus(t *testing.T) {
	var got api.StatusRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		_ = json.NewEncoder(w).Encode(api.StatusResponse{Accepted: true})
	}))
	defer srv.Close()

	client := NewHTTPControlPlaneClient(srv.URL, "", srv.Client())
	err := client.SendStatus(context.Background(), "r1", api.StatusRequest{Healthy: true, RequestsTotal: 7})
	if err != nil {
		t.Fatalf("send status: %v", err)
	}
	if !got.Healthy || got.RequestsTotal != 7 {
		t.Errorf("unexpected status body: %+v", got)
	}
}

func TestClientErrorStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(api.ErrorResponse{Error: "radlet not registered"})
	}))
	defer srv.Close()

	client := NewHTTPControlPlaneClient(srv.URL, "", srv.Client())
	err := client.SendStatus(context.Background(), "r1", api.StatusRequest{})
	if err == nil {
		t.Fatal("expected error for non-2xx response")
	}
}
