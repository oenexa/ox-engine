package config

import (
	"testing"
)

func TestLoadAndValidateConfig(t *testing.T) {
	if _, err := Load(""); err == nil {
		t.Fatalf("expected error for empty service name")
	}

	t.Setenv("OX_HTTP_PORT", "8085")
	t.Setenv("OX_GRPC_PORT", "9095")
	t.Setenv("OX_ENV", "staging")
	cfg, err := Load("ox-identity")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HTTPPort != 8085 || cfg.GRPCPort != 9095 || cfg.Environment != "staging" {
		t.Fatalf("unexpected config values: %+v", cfg)
	}

	t.Setenv("OX_HTTP_PORT", "9095")
	if _, err := Load("ox-identity"); err == nil {
		t.Fatalf("expected port collision error")
	}

	t.Setenv("OX_HTTP_PORT", "notanumber")
	if _, err := Load("ox-identity"); err == nil {
		t.Fatalf("expected invalid integer error")
	}
	t.Setenv("OX_HTTP_PORT", "8085")
	t.Setenv("OX_GRPC_PORT", "notanumber")
	if _, err := Load("ox-identity"); err == nil {
		t.Fatalf("expected invalid grpc port error")
	}
	t.Setenv("OX_GRPC_PORT", "9095")
	t.Setenv("OX_HTTP_PORT", "70000")
	if _, err := Load("ox-identity"); err == nil {
		t.Fatalf("expected out of range http port error")
	}
	t.Setenv("OX_HTTP_PORT", "8085")
	t.Setenv("OX_GRPC_PORT", "0")
	if _, err := Load("ox-identity"); err == nil {
		t.Fatalf("expected out of range grpc port error")
	}
}
