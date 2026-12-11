// Command spherad-testclient sends a RADIUS Access-Request to a radlet and
// prints the response with basic timing information.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/fontoura/spheradius/internal/testclient"
)

func main() {
	fs := flag.NewFlagSet("spherad-testclient", flag.ExitOnError)
	server := fs.String("server", "", "target radlet host or IP (required)")
	port := fs.Int("port", 1812, "radlet RADIUS auth port")
	secret := fs.String("secret", "", "RADIUS shared secret (required)")
	username := fs.String("username", "", "username to authenticate (required)")
	password := fs.String("password", "", "password to authenticate")
	timeout := fs.Duration("timeout", 5*time.Second, "request timeout")
	if err := fs.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}

	req := testclient.Request{
		Server:   *server,
		Port:     *port,
		Secret:   *secret,
		Username: *username,
		Password: *password,
	}

	ctx, cancel := context.WithTimeout(context.Background(), *timeout)
	defer cancel()

	result, err := testclient.Send(ctx, req, testclient.DefaultExchanger)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Printf("Response: %s\n", result.Code)
	fmt.Printf("Elapsed:  %s\n", result.Elapsed.Round(time.Microsecond))
	if !result.Accepted {
		os.Exit(1)
	}
}
