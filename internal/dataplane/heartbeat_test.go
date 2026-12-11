package dataplane

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/fontoura/spheradius/internal/api"
)

type recordingClient struct {
	mu       sync.Mutex
	statuses []api.StatusRequest
	failNext bool
}

func (c *recordingClient) Register(context.Context, api.RegisterRequest) (api.RadletConfig, error) {
	return api.RadletConfig{}, nil
}

func (c *recordingClient) FetchConfig(context.Context, string) (api.RadletConfig, error) {
	return api.RadletConfig{}, nil
}

func (c *recordingClient) SendStatus(_ context.Context, _ string, status api.StatusRequest) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failNext {
		c.failNext = false
		return errors.New("control plane down")
	}
	c.statuses = append(c.statuses, status)
	return nil
}

func (c *recordingClient) count() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.statuses)
}

type staticMetrics struct {
	m Metrics
}

func (s staticMetrics) Metrics() Metrics { return s.m }

func TestHeartbeatSendsImmediately(t *testing.T) {
	client := &recordingClient{}
	metrics := staticMetrics{m: Metrics{Healthy: true, RequestsTotal: 3}}
	loop := NewHeartbeatLoop(client, "r1", time.Hour, metrics, nil)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		loop.Run(ctx)
		close(done)
	}()

	waitFor(t, func() bool { return client.count() >= 1 })
	cancel()
	<-done

	client.mu.Lock()
	defer client.mu.Unlock()
	if client.statuses[0].RequestsTotal != 3 || !client.statuses[0].Healthy {
		t.Errorf("unexpected first status: %+v", client.statuses[0])
	}
}

func TestHeartbeatTicks(t *testing.T) {
	client := &recordingClient{}
	loop := NewHeartbeatLoop(client, "r1", 10*time.Millisecond, staticMetrics{}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	go loop.Run(ctx)
	waitFor(t, func() bool { return client.count() >= 3 })
	cancel()
}

func TestHeartbeatContinuesAfterFailure(t *testing.T) {
	client := &recordingClient{failNext: true}
	loop := NewHeartbeatLoop(client, "r1", 10*time.Millisecond, staticMetrics{}, nil)

	ctx, cancel := context.WithCancel(context.Background())
	go loop.Run(ctx)
	waitFor(t, func() bool { return client.count() >= 1 })
	cancel()
}

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("condition not met before timeout")
}
