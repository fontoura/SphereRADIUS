package dataplane

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/fontoura/spheradius/internal/api"
	"github.com/fontoura/spheradius/internal/config"
)

// ControlPlaneClient is the radlet's view of the Control Plane management
// API. It is an interface so the startup flow can be tested with a fake.
type ControlPlaneClient interface {
	Register(ctx context.Context, req api.RegisterRequest) (api.RadletConfig, error)
	FetchConfig(ctx context.Context, radletID string) (api.RadletConfig, error)
	SendStatus(ctx context.Context, radletID string, status api.StatusRequest) error
}

// HTTPControlPlaneClient talks to the Control Plane radlet management
// endpoints over HTTP/JSON. It attaches the optional bearer token to every
// call.
type HTTPControlPlaneClient struct {
	baseURL    string
	token      string
	httpClient *http.Client
}

var _ ControlPlaneClient = (*HTTPControlPlaneClient)(nil)

// NewHTTPControlPlaneClient creates a client for the given base URL and
// optional bearer token. If httpClient is nil a default client with a timeout
// is used.
func NewHTTPControlPlaneClient(baseURL, token string, httpClient *http.Client) *HTTPControlPlaneClient {
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 15 * time.Second}
	}
	return &HTTPControlPlaneClient{baseURL: baseURL, token: token, httpClient: httpClient}
}

// Register registers or refreshes this radlet and returns the effective config
// from the register response.
func (c *HTTPControlPlaneClient) Register(ctx context.Context, req api.RegisterRequest) (api.RadletConfig, error) {
	var resp api.RegisterResponse
	path := config.APIBasePath + "/radlets/register"
	if err := c.doJSON(ctx, http.MethodPost, path, req, &resp); err != nil {
		return api.RadletConfig{}, err
	}
	return resp.Config, nil
}

// FetchConfig re-fetches the effective config for this radlet, used for
// re-sync after registration.
func (c *HTTPControlPlaneClient) FetchConfig(ctx context.Context, radletID string) (api.RadletConfig, error) {
	var resp api.ConfigResponse
	path := config.APIBasePath + "/radlets/" + radletID + "/config"
	if err := c.doJSON(ctx, http.MethodGet, path, nil, &resp); err != nil {
		return api.RadletConfig{}, err
	}
	return resp.Config, nil
}

// SendStatus reports heartbeat and runtime metrics for this radlet.
func (c *HTTPControlPlaneClient) SendStatus(ctx context.Context, radletID string, status api.StatusRequest) error {
	var resp api.StatusResponse
	path := config.APIBasePath + "/radlets/" + radletID + "/status"
	return c.doJSON(ctx, http.MethodPost, path, status, &resp)
}

func (c *HTTPControlPlaneClient) doJSON(ctx context.Context, method, path string, body, out any) error {
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("marshal request: %w", err)
		}
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return fmt.Errorf("build request: %w", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("%s %s: unexpected status %d: %s", method, path, resp.StatusCode, readError(resp.Body))
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("decode response: %w", err)
		}
	}
	return nil
}

func readError(body io.Reader) string {
	var errResp api.ErrorResponse
	if err := json.NewDecoder(body).Decode(&errResp); err == nil && errResp.Error != "" {
		return errResp.Error
	}
	return "no error detail"
}
