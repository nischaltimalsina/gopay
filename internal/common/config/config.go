package config

import (
	"log/slog"
	"os"
	"strconv"
)

type Config struct {
	Port                string
	DatabaseURL         string
	LogLevel            slog.Level
	Environment         string
	MACMasterKeyHex     string // Hex-encoded 16-byte MAC_MASTER_KEY (optional, empty disables MAC verification)
	SettlementCutoffHour int   // Hour (0-23) for daily settlement cutoff (default: 23 = 11 PM)
	SettlementFeeRateBps int64 // Fee rate in basis points (default: 150 = 1.5%)
	RedisURL            string // Redis connection URL (empty = no cache)
	MetricsEnabled      bool   // Enable Prometheus /metrics endpoint
	MetricsCollectSec   int    // Gauge collection interval in seconds (default: 30)

	// Authentication
	JWTSecret string // Secret for signing JWT tokens (required in production)

	// Fraud detection thresholds
	FraudCounterGapThreshold  int64 // Min counter gap to trigger alert (default: 5)
	FraudSilentDaysThreshold  int   // Days without sync to trigger alert (default: 14)
	FraudVelocityWindowMin    int   // Velocity check window in minutes (default: 60)
	FraudVelocityTxnThreshold int64 // Max txns in velocity window (default: 50)
	FraudVelocityAmtThreshold int64 // Max amount in velocity window in paisa (default: 50000000)

	// Float invariant thresholds (paisa)
	FloatAlertThreshold    int64 // Invariant difference for "alert" status (default: 100)
	FloatCriticalThreshold int64 // Invariant difference for "critical" status (default: 0 = any above alert)

	// Scheduler per-task timeouts (minutes)
	SchedulerSettlementTimeoutMin int // Default: 10
	SchedulerComplianceTimeoutMin int // Default: 5
	SchedulerFraudTimeoutMin      int // Default: 5
}

func Load() *Config {
	return &Config{
		Port:                 getEnv("PORT", "8080"),
		DatabaseURL:          getEnv("DATABASE_URL", "postgres://gopay:gopay@localhost:5432/gopay?sslmode=disable"),
		LogLevel:             parseLogLevel(getEnv("LOG_LEVEL", "info")),
		Environment:          getEnv("ENVIRONMENT", "development"),
		MACMasterKeyHex:      getEnv("MAC_MASTER_KEY_HEX", ""),
		SettlementCutoffHour: parseIntEnv("SETTLEMENT_CUTOFF_HOUR", 23),
		SettlementFeeRateBps: parseInt64Env("SETTLEMENT_FEE_RATE_BPS", 150),
		RedisURL:             getEnv("REDIS_URL", ""),
		MetricsEnabled:       parseBoolEnv("METRICS_ENABLED", true),
		MetricsCollectSec:    parseIntEnv("METRICS_COLLECT_SEC", 30),

		JWTSecret: getEnv("JWT_SECRET", ""),

		FraudCounterGapThreshold:  parseInt64Env("FRAUD_COUNTER_GAP_THRESHOLD", 5),
		FraudSilentDaysThreshold:  parseIntEnv("FRAUD_SILENT_DAYS_THRESHOLD", 14),
		FraudVelocityWindowMin:    parseIntEnv("FRAUD_VELOCITY_WINDOW_MIN", 60),
		FraudVelocityTxnThreshold: parseInt64Env("FRAUD_VELOCITY_TXN_THRESHOLD", 50),
		FraudVelocityAmtThreshold: parseInt64Env("FRAUD_VELOCITY_AMT_THRESHOLD", 50000000),

		FloatAlertThreshold:    parseInt64Env("FLOAT_ALERT_THRESHOLD", 100),
		FloatCriticalThreshold: parseInt64Env("FLOAT_CRITICAL_THRESHOLD", 0),

		SchedulerSettlementTimeoutMin: parseIntEnv("SCHEDULER_SETTLEMENT_TIMEOUT_MIN", 10),
		SchedulerComplianceTimeoutMin: parseIntEnv("SCHEDULER_COMPLIANCE_TIMEOUT_MIN", 5),
		SchedulerFraudTimeoutMin:      parseIntEnv("SCHEDULER_FRAUD_TIMEOUT_MIN", 5),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseLogLevel(s string) slog.Level {
	switch s {
	case "debug":
		return slog.LevelDebug
	case "warn":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func parseIntEnv(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return i
}

func parseInt64Env(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return fallback
	}
	return i
}

func parseBoolEnv(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
