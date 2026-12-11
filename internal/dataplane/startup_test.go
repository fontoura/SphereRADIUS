package dataplane

import (
	"context"
	"errors"
	"testing"

	"github.com/fontoura/spheradius/internal/api"
)

type fakeRegistrar struct {
	failures int
	calls    int
}

func (f *fakeRegistrar) Register(context.Context, api.RegisterRequest) (api.RadletConfig, error) {
	f.calls++
	if f.calls <= f.failures {
		return api.RadletConfig{}, errors.New("control plane unavailable")
	}
	return api.RadletConfig{Version: "v1"}, nil
}

func (f *fakeRegistrar) FetchConfig(context.Context, string) (api.RadletConfig, error) {
	return api.RadletConfig{Version: "v1"}, nil
}

func (f *fakeRegistrar) SendStatus(context.Context, string, api.StatusRequest) error {
	return nil
}

func TestRegisterWithRetrySucceedsAfterFailures(t *testing.T) {
	reg := &fakeRegistrar{failures: 2}
	oldBase, oldMax := registerBaseBackoffVar, registerMaxBackoffVar
	registerBaseBackoffVar, registerMaxBackoffVar = 0, 0
	defer func() { registerBaseBackoffVar, registerMaxBackoffVar = oldBase, oldMax }()

	cfg, err := RegisterWithRetry(context.Background(), reg, Bootstrap{RadletID: "r1"}, "0.1", "host", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Version != "v1" {
		t.Errorf("unexpected config: %+v", cfg)
	}
	if reg.calls != 3 {
		t.Errorf("expected 3 attempts, got %d", reg.calls)
	}
}

func TestRegisterWithRetryCancelled(t *testing.T) {
	reg := &fakeRegistrar{failures: 100}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := RegisterWithRetry(ctx, reg, Bootstrap{RadletID: "r1"}, "0.1", "host", nil)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancelled, got %v", err)
	}
}
