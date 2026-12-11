// Package cli implements the logic behind the spherad status command: it
// queries the Control Plane GraphQL API and formats the result.
package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// StatusClient queries the Control Plane GraphQL endpoint for system status.
type StatusClient struct {
	endpoint   string
	httpClient *http.Client
}

// NewStatusClient creates a client for the given GraphQL endpoint URL. If
// httpClient is nil a default client with a timeout is used.
func NewStatusClient(endpoint string, httpClient *http.Client) *StatusClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &StatusClient{endpoint: endpoint, httpClient: httpClient}
}

// Radlet is the view of a single radlet returned by the status query.
type Radlet struct {
	ID            string `json:"id"`
	Healthy       bool   `json:"healthy"`
	Stale         bool   `json:"stale"`
	LastSeenAt    string `json:"lastSeenAt"`
	Version       string `json:"version"`
	UptimeSeconds int64  `json:"uptimeSeconds"`
	RequestsTotal int64  `json:"requestsTotal"`
	AcceptsTotal  int64  `json:"acceptsTotal"`
	RejectsTotal  int64  `json:"rejectsTotal"`
	LastError     string `json:"lastError"`
}

// SystemStatus is the aggregate view returned by the status query.
type SystemStatus struct {
	TotalRadlets   int   `json:"totalRadlets"`
	HealthyRadlets int   `json:"healthyRadlets"`
	StaleRadlets   int   `json:"staleRadlets"`
	RequestsTotal  int64 `json:"requestsTotal"`
	AcceptsTotal   int64 `json:"acceptsTotal"`
	RejectsTotal   int64 `json:"rejectsTotal"`
}

// Status bundles the aggregate and per-radlet views.
type Status struct {
	System  SystemStatus
	Radlets []Radlet
}

const statusQuery = `query {
  systemStatus {
    totalRadlets
    healthyRadlets
    staleRadlets
    requestsTotal
    acceptsTotal
    rejectsTotal
  }
  radlets {
    id
    healthy
    stale
    lastSeenAt
    version
    uptimeSeconds
    requestsTotal
    acceptsTotal
    rejectsTotal
    lastError
  }
}`

type graphqlResponse struct {
	Data struct {
		SystemStatus SystemStatus `json:"systemStatus"`
		Radlets      []Radlet     `json:"radlets"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// FetchStatus runs the status query against the Control Plane and returns the
// combined result.
func (c *StatusClient) FetchStatus(ctx context.Context) (Status, error) {
	body, err := json.Marshal(map[string]string{"query": statusQuery})
	if err != nil {
		return Status{}, fmt.Errorf("marshal query: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return Status{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Status{}, fmt.Errorf("query control plane: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return Status{}, fmt.Errorf("control plane returned status %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Status{}, fmt.Errorf("read response: %w", err)
	}

	var parsed graphqlResponse
	if err := json.Unmarshal(data, &parsed); err != nil {
		return Status{}, fmt.Errorf("decode response: %w", err)
	}
	if len(parsed.Errors) > 0 {
		messages := make([]string, 0, len(parsed.Errors))
		for _, e := range parsed.Errors {
			messages = append(messages, e.Message)
		}
		return Status{}, fmt.Errorf("graphql errors: %s", strings.Join(messages, "; "))
	}

	return Status{
		System:  parsed.Data.SystemStatus,
		Radlets: parsed.Data.Radlets,
	}, nil
}
