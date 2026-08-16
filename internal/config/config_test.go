package config

import (
	"os"
	"testing"
)

func TestDefaultValid(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("Default should be valid: %v", err)
	}
}

func TestLoadEnvOverrides(t *testing.T) {
	for _, k := range os.Environ() {
		if len(k) > 7 && k[:8] == "LINKHUB_" {
			key := k
			for i := 0; i < len(k); i++ {
				if k[i] == '=' {
					key = k[:i]
					break
				}
			}
			os.Unsetenv(key)
		}
	}
	t.Setenv("LINKHUB_ADDR", ":9999")
	t.Setenv("LINKHUB_AUTH_TOKEN", "secret")
	t.Setenv("LINKHUB_RATE_LIMIT", "200")
	t.Setenv("LINKHUB_LOG_LEVEL", "debug")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Addr != ":9999" {
		t.Errorf("Addr = %q", cfg.Addr)
	}
	if !cfg.AuthEnabled() {
		t.Error("auth should be enabled")
	}
	if cfg.RateLimit != 200 {
		t.Errorf("RateLimit = %d", cfg.RateLimit)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q", cfg.LogLevel)
	}
}

func TestValidateRejects(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(*Config)
	}{
		{"empty addr", func(c *Config) { c.Addr = "" }},
		{"bad log level", func(c *Config) { c.LogLevel = "verbose" }},
		{"base62 length too short", func(c *Config) { c.Base62Length = 2 }},
		{"base62 length too long", func(c *Config) { c.Base62Length = 20 }},
		{"negative rate limit", func(c *Config) { c.RateLimit = -1 }},
	}
	for _, c := range cases {
		cfg := Default()
		c.mutate(&cfg)
		if err := cfg.Validate(); err == nil {
			t.Errorf("%s: expected validation error", c.name)
		}
	}
}
