package dataplane

import "testing"

func TestLoadBootstrap(t *testing.T) {
	t.Setenv("RADLET_ID", "r1")
	t.Setenv("CONTROL_PLANE_URL", "http://control:8080/")
	t.Setenv("CONTROL_PLANE_TOKEN", "secret")

	boot, err := LoadBootstrap()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if boot.RadletID != "r1" {
		t.Errorf("unexpected radlet id: %q", boot.RadletID)
	}
	if boot.ControlPlaneURL != "http://control:8080" {
		t.Errorf("trailing slash should be trimmed: %q", boot.ControlPlaneURL)
	}
	if boot.ControlPlaneToken != "secret" {
		t.Errorf("unexpected token: %q", boot.ControlPlaneToken)
	}
}

func TestLoadBootstrapMissingRequired(t *testing.T) {
	t.Setenv("RADLET_ID", "")
	t.Setenv("CONTROL_PLANE_URL", "http://control:8080")
	if _, err := LoadBootstrap(); err == nil {
		t.Error("expected error for missing RADLET_ID")
	}

	t.Setenv("RADLET_ID", "r1")
	t.Setenv("CONTROL_PLANE_URL", "")
	if _, err := LoadBootstrap(); err == nil {
		t.Error("expected error for missing CONTROL_PLANE_URL")
	}
}
