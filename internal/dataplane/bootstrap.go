// Package dataplane implements the radlet: it bootstraps from local settings,
// registers with the Control Plane, pulls config, and processes RADIUS.
package dataplane

import (
	"fmt"
	"os"
	"strings"
)

// Bootstrap holds the local startup settings a radlet needs before it can talk
// to the Control Plane. These come from the environment.
type Bootstrap struct {
	RadletID          string
	ControlPlaneURL   string
	ControlPlaneToken string
}

// LoadBootstrap reads bootstrap settings from environment variables:
// RADLET_ID, CONTROL_PLANE_URL, and the optional CONTROL_PLANE_TOKEN.
func LoadBootstrap() (Bootstrap, error) {
	b := Bootstrap{
		RadletID:          strings.TrimSpace(os.Getenv("RADLET_ID")),
		ControlPlaneURL:   strings.TrimRight(strings.TrimSpace(os.Getenv("CONTROL_PLANE_URL")), "/"),
		ControlPlaneToken: strings.TrimSpace(os.Getenv("CONTROL_PLANE_TOKEN")),
	}
	if b.RadletID == "" {
		return Bootstrap{}, fmt.Errorf("RADLET_ID is required")
	}
	if b.ControlPlaneURL == "" {
		return Bootstrap{}, fmt.Errorf("CONTROL_PLANE_URL is required")
	}
	return b, nil
}
