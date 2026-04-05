package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	cfg := Load()
	if cfg.Port != "8080" {
		t.Fatalf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.SettlementCutoffHour != 23 {
		t.Fatalf("expected default cutoff hour 23, got %d", cfg.SettlementCutoffHour)
	}
	if cfg.SettlementFeeRateBps != 150 {
		t.Fatalf("expected default fee rate 150, got %d", cfg.SettlementFeeRateBps)
	}
}

func TestSettlementConfigFromEnv(t *testing.T) {
	os.Setenv("SETTLEMENT_CUTOFF_HOUR", "18")
	os.Setenv("SETTLEMENT_FEE_RATE_BPS", "200")
	defer os.Unsetenv("SETTLEMENT_CUTOFF_HOUR")
	defer os.Unsetenv("SETTLEMENT_FEE_RATE_BPS")

	cfg := Load()
	if cfg.SettlementCutoffHour != 18 {
		t.Fatalf("expected cutoff hour 18, got %d", cfg.SettlementCutoffHour)
	}
	if cfg.SettlementFeeRateBps != 200 {
		t.Fatalf("expected fee rate 200, got %d", cfg.SettlementFeeRateBps)
	}
}

func TestInvalidEnvFallsBack(t *testing.T) {
	os.Setenv("SETTLEMENT_CUTOFF_HOUR", "notanumber")
	os.Setenv("SETTLEMENT_FEE_RATE_BPS", "xyz")
	defer os.Unsetenv("SETTLEMENT_CUTOFF_HOUR")
	defer os.Unsetenv("SETTLEMENT_FEE_RATE_BPS")

	cfg := Load()
	if cfg.SettlementCutoffHour != 23 {
		t.Fatalf("expected fallback cutoff hour 23, got %d", cfg.SettlementCutoffHour)
	}
	if cfg.SettlementFeeRateBps != 150 {
		t.Fatalf("expected fallback fee rate 150, got %d", cfg.SettlementFeeRateBps)
	}
}
