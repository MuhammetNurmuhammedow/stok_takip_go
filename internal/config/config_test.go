package config

import "testing"

func TestLoadSeedAdminEnvFallback(t *testing.T) {
	t.Setenv("SEED_ADMIN_USERNAME", "")
	t.Setenv("SEED_ADMIN_PASSWORD", "")
	t.Setenv("SUPER_ADMIN_USERNAME", "fallback_admin")
	t.Setenv("SUPER_ADMIN_PASSWORD", "fallback_pass")

	cfg := Load()
	if cfg.SeedAdminUser != "fallback_admin" {
		t.Fatalf("SeedAdminUser = %q, want fallback_admin", cfg.SeedAdminUser)
	}
	if cfg.SeedAdminPass != "fallback_pass" {
		t.Fatalf("SeedAdminPass = %q, want fallback_pass", cfg.SeedAdminPass)
	}

	// SEED_ADMIN_* takes precedence over SUPER_ADMIN_*
	t.Setenv("SEED_ADMIN_USERNAME", "seed_admin")
	t.Setenv("SEED_ADMIN_PASSWORD", "seed_pass")
	cfg = Load()
	if cfg.SeedAdminUser != "seed_admin" {
		t.Fatalf("SeedAdminUser = %q, want seed_admin", cfg.SeedAdminUser)
	}
	if cfg.SeedAdminPass != "seed_pass" {
		t.Fatalf("SeedAdminPass = %q, want seed_pass", cfg.SeedAdminPass)
	}
}
