package graphql

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/fontoura/spheradius/internal/control"
)

func newTestHandler(t *testing.T) (*httptest.Server, *control.Registry) {
	t.Helper()
	registry := control.NewRegistry(30 * time.Second)
	handler, err := NewHandler(NewRegistrySource(registry), nil)
	if err != nil {
		t.Fatalf("new handler: %v", err)
	}
	mux := http.NewServeMux()
	mux.Handle("/graphql", handler)
	return httptest.NewServer(mux), registry
}

func query(t *testing.T, url, q string) map[string]any {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"query": q})
	resp, err := http.Post(url+"/graphql", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errs, ok := out["errors"]; ok {
		t.Fatalf("graphql errors: %v", errs)
	}
	return out["data"].(map[string]any)
}

func TestRadletsQuery(t *testing.T) {
	srv, registry := newTestHandler(t)
	defer srv.Close()

	registry.Register(control.Registration{RadletID: "r1", Version: "0.1"})
	registry.UpdateStatus("r1", control.StatusUpdate{Healthy: true, RequestsTotal: 3})

	data := query(t, srv.URL, `{ radlets { id healthy requestsTotal version } }`)
	radlets := data["radlets"].([]any)
	if len(radlets) != 1 {
		t.Fatalf("expected 1 radlet, got %d", len(radlets))
	}
	first := radlets[0].(map[string]any)
	if first["id"] != "r1" || first["healthy"] != true {
		t.Errorf("unexpected radlet: %v", first)
	}
}

func TestRadletByID(t *testing.T) {
	srv, registry := newTestHandler(t)
	defer srv.Close()
	registry.Register(control.Registration{RadletID: "r1"})

	data := query(t, srv.URL, `{ radlet(id: "r1") { id } }`)
	radlet := data["radlet"].(map[string]any)
	if radlet["id"] != "r1" {
		t.Errorf("expected r1, got %v", radlet["id"])
	}
}

func TestRadletByIDMissing(t *testing.T) {
	srv, _ := newTestHandler(t)
	defer srv.Close()

	data := query(t, srv.URL, `{ radlet(id: "missing") { id } }`)
	if data["radlet"] != nil {
		t.Errorf("expected nil radlet, got %v", data["radlet"])
	}
}

func TestSystemStatusQuery(t *testing.T) {
	srv, registry := newTestHandler(t)
	defer srv.Close()

	registry.Register(control.Registration{RadletID: "r1"})
	registry.UpdateStatus("r1", control.StatusUpdate{Healthy: true, RequestsTotal: 10, AcceptsTotal: 6, RejectsTotal: 4})
	registry.Register(control.Registration{RadletID: "r2"})
	registry.UpdateStatus("r2", control.StatusUpdate{Healthy: true, RequestsTotal: 5, AcceptsTotal: 5})

	data := query(t, srv.URL, `{ systemStatus { totalRadlets healthyRadlets requestsTotal acceptsTotal rejectsTotal } }`)
	status := data["systemStatus"].(map[string]any)
	if status["totalRadlets"].(float64) != 2 {
		t.Errorf("expected 2 total radlets, got %v", status["totalRadlets"])
	}
	if status["requestsTotal"].(float64) != 15 {
		t.Errorf("expected 15 requests, got %v", status["requestsTotal"])
	}
}

func TestStaleRadletNotHealthy(t *testing.T) {
	registry := control.NewRegistry(30 * time.Second)
	current := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	registry.SetClock(func() time.Time { return current })
	registry.Register(control.Registration{RadletID: "r1"})
	registry.UpdateStatus("r1", control.StatusUpdate{Healthy: true})
	current = current.Add(60 * time.Second)

	source := NewRegistrySource(registry)
	view, ok := source.Radlet("r1")
	if !ok {
		t.Fatal("expected radlet")
	}
	if !view.Stale || view.Healthy {
		t.Errorf("stale radlet should be unhealthy: %+v", view)
	}
}

func TestGetRequestRejected(t *testing.T) {
	srv, _ := newTestHandler(t)
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/graphql")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", resp.StatusCode)
	}
}
