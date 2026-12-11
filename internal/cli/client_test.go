package cli

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		resp := map[string]any{
			"data": map[string]any{
				"systemStatus": map[string]any{
					"totalRadlets":   2,
					"healthyRadlets": 1,
					"staleRadlets":   1,
					"requestsTotal":  10,
					"acceptsTotal":   7,
					"rejectsTotal":   3,
				},
				"radlets": []map[string]any{
					{"id": "r1", "healthy": true, "requestsTotal": 10},
				},
			},
		}
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	client := NewStatusClient(srv.URL, srv.Client())
	status, err := client.FetchStatus(context.Background())
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}
	if status.System.TotalRadlets != 2 || status.System.AcceptsTotal != 7 {
		t.Errorf("unexpected system status: %+v", status.System)
	}
	if len(status.Radlets) != 1 || status.Radlets[0].ID != "r1" {
		t.Errorf("unexpected radlets: %+v", status.Radlets)
	}
}

func TestFetchStatusGraphQLErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"errors": []map[string]any{{"message": "boom"}},
		})
	}))
	defer srv.Close()

	client := NewStatusClient(srv.URL, srv.Client())
	if _, err := client.FetchStatus(context.Background()); err == nil {
		t.Fatal("expected error from graphql errors")
	}
}

func TestFetchStatusHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	client := NewStatusClient(srv.URL, srv.Client())
	if _, err := client.FetchStatus(context.Background()); err == nil {
		t.Fatal("expected error from non-200 status")
	}
}
