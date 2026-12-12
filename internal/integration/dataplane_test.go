package integration

import (
	"context"
	"net"
	"strconv"
	"testing"
	"time"

	radiuslib "layeh.com/radius"

	"github.com/fontoura/spheradius/internal/auth"
	"github.com/fontoura/spheradius/internal/radius"
	"github.com/fontoura/spheradius/internal/testclient"
)

type stubAuthenticator struct {
	valid map[string]string
}

func (s stubAuthenticator) Name() string { return "stub" }

func (s stubAuthenticator) Authenticate(_ context.Context, username, password string) error {
	if want, ok := s.valid[username]; ok && want == password {
		return nil
	}
	return auth.ErrInvalidCredentials
}

func startRADIUS(t *testing.T) (string, int, string) {
	t.Helper()
	port := reserveUDPPort(t)
	secret := "testing123"
	srv := radius.NewServer(radius.DeploymentConfig{
		Name:           "default",
		ListenIP:       "127.0.0.1",
		AuthPort:       port,
		SharedSecret:   secret,
		Authenticators: []auth.Authenticator{stubAuthenticator{valid: map[string]string{"alice": "alicepass"}}},
	}, radius.NewCounters(), discardLogger())

	go func() { _ = srv.ListenAndServe() }()
	t.Cleanup(func() { _ = srv.Shutdown(context.Background()) })
	waitForUDP(t, "127.0.0.1", port)
	return "127.0.0.1", port, secret
}

func TestRADIUSAuthPathAccept(t *testing.T) {
	server, port, secret := startRADIUS(t)

	result, err := testclient.Send(context.Background(), testclient.Request{
		Server:   server,
		Port:     port,
		Secret:   secret,
		Username: "alice",
		Password: "alicepass",
	}, testclient.DefaultExchanger)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if !result.Accepted || result.Code != radiuslib.CodeAccessAccept.String() {
		t.Errorf("expected Access-Accept, got %+v", result)
	}
}

func TestRADIUSAuthPathReject(t *testing.T) {
	server, port, secret := startRADIUS(t)

	result, err := testclient.Send(context.Background(), testclient.Request{
		Server:   server,
		Port:     port,
		Secret:   secret,
		Username: "alice",
		Password: "wrong",
	}, testclient.DefaultExchanger)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if result.Accepted || result.Code != radiuslib.CodeAccessReject.String() {
		t.Errorf("expected Access-Reject, got %+v", result)
	}
}

func reserveUDPPort(t *testing.T) int {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	port := conn.LocalAddr().(*net.UDPAddr).Port
	_ = conn.Close()
	return port
}

func waitForUDP(t *testing.T, ip string, port int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.Dial("udp", net.JoinHostPort(ip, strconv.Itoa(port)))
		if err == nil {
			_ = conn.Close()
			time.Sleep(50 * time.Millisecond)
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}
