package config

import (
	"testing"
	"time"
)

func TestLoadRateWindowFromEnvironment(t *testing.T) {
	t.Setenv("LINKHUB_RATE_WINDOW", "2s")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RateWindow != 2*time.Second {
		t.Fatalf("RateWindow = %s", cfg.RateWindow)
	}
}
