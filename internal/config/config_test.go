package config

import "testing"

func TestLoadRejectsInvalidPort(t *testing.T) {
	t.Setenv("PORT", "70000")

	if _, err := Load(); err == nil {
		t.Fatal("Load() accepted a port outside the valid range")
	}
}

func TestLoadUsesPortFromEnvironment(t *testing.T) {
	t.Setenv("PORT", "4300")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Server.Port != "4300" {
		t.Fatalf("server port = %q, want %q", cfg.Server.Port, "4300")
	}
}
