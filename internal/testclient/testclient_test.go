package testclient

import (
	"context"
	"errors"
	"testing"

	radiuslib "layeh.com/radius"
	"layeh.com/radius/rfc2865"
)

func validRequest() Request {
	return Request{
		Server:   "127.0.0.1",
		Port:     1812,
		Secret:   "testing123",
		Username: "alice",
		Password: "secret",
	}
}

func TestSendAccept(t *testing.T) {
	var sentUser, sentPass string
	exchange := func(_ context.Context, packet *radiuslib.Packet, _ string) (*radiuslib.Packet, error) {
		sentUser = rfc2865.UserName_GetString(packet)
		sentPass = rfc2865.UserPassword_GetString(packet)
		return packet.Response(radiuslib.CodeAccessAccept), nil
	}

	result, err := Send(context.Background(), validRequest(), exchange)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if !result.Accepted || result.Code != "Access-Accept" {
		t.Errorf("expected accept, got %+v", result)
	}
	if sentUser != "alice" || sentPass != "secret" {
		t.Errorf("credentials not set: user=%q pass=%q", sentUser, sentPass)
	}
}

func TestSendReject(t *testing.T) {
	exchange := func(_ context.Context, packet *radiuslib.Packet, _ string) (*radiuslib.Packet, error) {
		return packet.Response(radiuslib.CodeAccessReject), nil
	}

	result, err := Send(context.Background(), validRequest(), exchange)
	if err != nil {
		t.Fatalf("send: %v", err)
	}
	if result.Accepted || result.Code != "Access-Reject" {
		t.Errorf("expected reject, got %+v", result)
	}
}

func TestSendExchangeError(t *testing.T) {
	exchange := func(context.Context, *radiuslib.Packet, string) (*radiuslib.Packet, error) {
		return nil, errors.New("timeout")
	}
	if _, err := Send(context.Background(), validRequest(), exchange); err == nil {
		t.Fatal("expected error from exchange failure")
	}
}

func TestValidate(t *testing.T) {
	cases := map[string]func(*Request){
		"missing server":   func(r *Request) { r.Server = "" },
		"bad port":         func(r *Request) { r.Port = 0 },
		"missing secret":   func(r *Request) { r.Secret = "" },
		"missing username": func(r *Request) { r.Username = "" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			req := validRequest()
			mutate(&req)
			if err := req.Validate(); err == nil {
				t.Error("expected validation error")
			}
		})
	}
}

func TestSendValidatesBeforeExchange(t *testing.T) {
	called := false
	exchange := func(context.Context, *radiuslib.Packet, string) (*radiuslib.Packet, error) {
		called = true
		return nil, nil
	}
	req := validRequest()
	req.Server = ""
	if _, err := Send(context.Background(), req, exchange); err == nil {
		t.Fatal("expected validation error")
	}
	if called {
		t.Error("exchange should not be called when validation fails")
	}
}
