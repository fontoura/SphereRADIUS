// Package testclient implements the logic for spherad-testclient: it sends a
// RADIUS Access-Request and reports the parsed response with timing.
package testclient

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	radiuslib "layeh.com/radius"
	"layeh.com/radius/rfc2865"
)

// Request describes a single Access-Request to send to a radlet.
type Request struct {
	Server   string
	Port     int
	Secret   string
	Username string
	Password string
}

// Result holds the outcome of an Access-Request exchange.
type Result struct {
	Code     string
	Accepted bool
	Elapsed  time.Duration
}

// Exchanger sends a RADIUS packet to an address and returns the response. The
// real implementation uses the RADIUS library; tests use a fake.
type Exchanger func(ctx context.Context, packet *radiuslib.Packet, addr string) (*radiuslib.Packet, error)

// Validate checks that all required request fields are present.
func (r Request) Validate() error {
	if r.Server == "" {
		return fmt.Errorf("server is required")
	}
	if r.Port <= 0 || r.Port > 65535 {
		return fmt.Errorf("port must be between 1 and 65535, got %d", r.Port)
	}
	if r.Secret == "" {
		return fmt.Errorf("secret is required")
	}
	if r.Username == "" {
		return fmt.Errorf("username is required")
	}
	return nil
}

// Send builds an Access-Request from the given request and exchanges it using
// the provided Exchanger, returning the parsed result and timing.
func Send(ctx context.Context, req Request, exchange Exchanger) (Result, error) {
	if err := req.Validate(); err != nil {
		return Result{}, err
	}

	packet := radiuslib.New(radiuslib.CodeAccessRequest, []byte(req.Secret))
	if err := rfc2865.UserName_SetString(packet, req.Username); err != nil {
		return Result{}, fmt.Errorf("set username: %w", err)
	}
	if err := rfc2865.UserPassword_SetString(packet, req.Password); err != nil {
		return Result{}, fmt.Errorf("set password: %w", err)
	}

	addr := net.JoinHostPort(req.Server, strconv.Itoa(req.Port))
	start := time.Now()
	response, err := exchange(ctx, packet, addr)
	elapsed := time.Since(start)
	if err != nil {
		return Result{}, fmt.Errorf("exchange with %s: %w", addr, err)
	}

	return Result{
		Code:     response.Code.String(),
		Accepted: response.Code == radiuslib.CodeAccessAccept,
		Elapsed:  elapsed,
	}, nil
}

// DefaultExchanger is the production Exchanger backed by the RADIUS library.
func DefaultExchanger(ctx context.Context, packet *radiuslib.Packet, addr string) (*radiuslib.Packet, error) {
	return radiuslib.Exchange(ctx, packet, addr)
}
