package radius

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	radiuslib "layeh.com/radius"
	"layeh.com/radius/rfc2865"

	"github.com/fontoura/spheradius/internal/auth"
)

type fakeAuthenticator struct {
	name    string
	accept  map[string]string
	failErr error
}

func (f *fakeAuthenticator) Name() string { return f.name }

func (f *fakeAuthenticator) Authenticate(_ context.Context, username, password string) error {
	if f.failErr != nil {
		return f.failErr
	}
	if want, ok := f.accept[username]; ok && want == password {
		return nil
	}
	return auth.ErrInvalidCredentials
}

func newHandler(authenticators ...auth.Authenticator) (*authHandler, *Counters) {
	counters := NewCounters()
	return &authHandler{
		deployment:     "test",
		authenticators: authenticators,
		counters:       counters,
		logger:         testLogger(),
	}, counters
}

func TestAuthenticateAcceptsValidUser(t *testing.T) {
	h, _ := newHandler(&fakeAuthenticator{name: "a", accept: map[string]string{"alice": "secret"}})
	if !h.authenticate(context.Background(), "alice", "secret") {
		t.Error("expected valid user to authenticate")
	}
}

func TestAuthenticateRejectsBadPassword(t *testing.T) {
	h, _ := newHandler(&fakeAuthenticator{name: "a", accept: map[string]string{"alice": "secret"}})
	if h.authenticate(context.Background(), "alice", "wrong") {
		t.Error("expected wrong password to fail")
	}
}

func TestAuthenticateEmptyUsername(t *testing.T) {
	h, _ := newHandler(&fakeAuthenticator{name: "a", accept: map[string]string{"": ""}})
	if h.authenticate(context.Background(), "", "x") {
		t.Error("empty username should never authenticate")
	}
}

func TestAuthenticateTriesMultipleSources(t *testing.T) {
	first := &fakeAuthenticator{name: "first", accept: map[string]string{}}
	second := &fakeAuthenticator{name: "second", accept: map[string]string{"bob": "pw"}}
	h, _ := newHandler(first, second)
	if !h.authenticate(context.Background(), "bob", "pw") {
		t.Error("expected fallback to second source")
	}
}

func TestAuthenticateBackendErrorFailsClosed(t *testing.T) {
	h, _ := newHandler(&fakeAuthenticator{name: "a", failErr: errors.New("ldap down")})
	if h.authenticate(context.Background(), "alice", "secret") {
		t.Error("backend error should fail closed")
	}
}

func TestServerEndToEnd(t *testing.T) {
	counters := NewCounters()
	cfg := DeploymentConfig{
		Name:         "default",
		ListenIP:     "127.0.0.1",
		AuthPort:     freeUDPPort(t),
		SharedSecret: "testing123",
		Authenticators: []auth.Authenticator{
			&fakeAuthenticator{name: "a", accept: map[string]string{"alice": "secret"}},
		},
	}
	srv := NewServer(cfg, counters, testLogger())

	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	defer func() {
		_ = srv.Shutdown(context.Background())
	}()
	waitForListener(t, cfg.ListenIP, cfg.AuthPort)

	addr := net.JoinHostPort(cfg.ListenIP, itoa(cfg.AuthPort))

	accept := exchange(t, addr, cfg.SharedSecret, "alice", "secret")
	if accept.Code != radiuslib.CodeAccessAccept {
		t.Errorf("expected Access-Accept, got %s", accept.Code)
	}

	reject := exchange(t, addr, cfg.SharedSecret, "alice", "wrong")
	if reject.Code != radiuslib.CodeAccessReject {
		t.Errorf("expected Access-Reject, got %s", reject.Code)
	}

	reqs, accs, rejs := counters.Snapshot()
	if reqs != 2 || accs != 1 || rejs != 1 {
		t.Errorf("unexpected counters: requests=%d accepts=%d rejects=%d", reqs, accs, rejs)
	}
}

func exchange(t *testing.T, addr, secret, username, password string) *radiuslib.Packet {
	t.Helper()
	packet := radiuslib.New(radiuslib.CodeAccessRequest, []byte(secret))
	if err := rfc2865.UserName_SetString(packet, username); err != nil {
		t.Fatalf("set username: %v", err)
	}
	if err := rfc2865.UserPassword_SetString(packet, password); err != nil {
		t.Fatalf("set password: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	resp, err := radiuslib.Exchange(ctx, packet, addr)
	if err != nil {
		t.Fatalf("exchange: %v", err)
	}
	return resp
}

func freeUDPPort(t *testing.T) int {
	t.Helper()
	conn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("127.0.0.1")})
	if err != nil {
		t.Fatalf("reserve port: %v", err)
	}
	port := conn.LocalAddr().(*net.UDPAddr).Port
	_ = conn.Close()
	return port
}

func waitForListener(t *testing.T, ip string, port int) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		conn, err := net.Dial("udp", net.JoinHostPort(ip, itoa(port)))
		if err == nil {
			_ = conn.Close()
			time.Sleep(50 * time.Millisecond)
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
}
