package config

import "testing"

func TestLoad_RateLimitDefaults(t *testing.T) {
	t.Setenv("DB_PASSWORD", "x")
	t.Setenv("RATE_LIMIT_LOGIN_PER_MIN", "")
	t.Setenv("RATE_LIMIT_REFRESH_PER_MIN", "")
	t.Setenv("RATE_LIMIT_INTROSPECT_PER_MIN", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.RateLimit.LoginPerMin != 10 || cfg.RateLimit.RefreshPerMin != 30 || cfg.RateLimit.IntrospectPerMin != 60 {
		t.Fatalf("unexpected defaults: %+v", cfg.RateLimit)
	}
}

func TestLoad_RateLimitInvalidFallsBack(t *testing.T) {
	t.Setenv("DB_PASSWORD", "x")
	t.Setenv("RATE_LIMIT_LOGIN_PER_MIN", "0")
	t.Setenv("RATE_LIMIT_REFRESH_PER_MIN", "-1")
	t.Setenv("RATE_LIMIT_INTROSPECT_PER_MIN", "abc")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.RateLimit.LoginPerMin != 10 || cfg.RateLimit.RefreshPerMin != 30 || cfg.RateLimit.IntrospectPerMin != 60 {
		t.Fatalf("expected fallback: %+v", cfg.RateLimit)
	}
}

func TestLoad_RateLimitCustom(t *testing.T) {
	t.Setenv("DB_PASSWORD", "x")
	t.Setenv("RATE_LIMIT_LOGIN_PER_MIN", "5")
	t.Setenv("RATE_LIMIT_REFRESH_PER_MIN", "15")
	t.Setenv("RATE_LIMIT_INTROSPECT_PER_MIN", "120")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.RateLimit.LoginPerMin != 5 || cfg.RateLimit.RefreshPerMin != 15 || cfg.RateLimit.IntrospectPerMin != 120 {
		t.Fatalf("unexpected values: %+v", cfg.RateLimit)
	}
}
