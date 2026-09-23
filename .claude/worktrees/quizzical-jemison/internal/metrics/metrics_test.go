package metrics

import (
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

func TestMetricsRegistered(t *testing.T) {
	// Observe each metric to ensure it's registered
	HTTPRequestsTotal.WithLabelValues("GET", "/health", "200").Inc()
	HTTPRequestDuration.WithLabelValues("GET", "/health").Observe(0.005)
	TransactionsTotal.WithLabelValues("debit", "synced").Inc()
	TransactionAmountTotal.WithLabelValues("debit").Add(10000)
	SyncRequestsTotal.WithLabelValues("success").Inc()
	SyncDuration.Observe(0.5)
	SyncTransactionsAccepted.Inc()
	SyncTransactionsRejected.Inc()
	SyncTransactionsDuplicate.Inc()
	FloatSystemReserve.Set(1000000)
	FloatEscrowBalance.Set(1000000)
	FloatInvariantDrift.Set(0)
	BlacklistCacheHits.Inc()
	BlacklistCacheMisses.Inc()
	BlacklistActiveCount.Set(5)
	JobQueueDepth.WithLabelValues("settlement").Set(3)
	JobsProcessedTotal.WithLabelValues("settlement", "success").Inc()
	ActiveCardsCount.Set(100)
	ActiveMerchantsCount.Set(10)
	ActiveTerminalsCount.Set(20)
	ActiveAgentsCount.Set(5)
	SettlementsTotal.WithLabelValues("completed").Inc()
	SettlementAmountTotal.Add(500000)
	ClearingAgeSeconds.Set(3600)

	gathered, err := prometheus.DefaultGatherer.Gather()
	if err != nil {
		t.Fatalf("failed to gather metrics: %v", err)
	}

	registered := make(map[string]bool)
	for _, mf := range gathered {
		registered[mf.GetName()] = true
	}

	expected := []string{
		"gopay_http_requests_total",
		"gopay_http_request_duration_seconds",
		"gopay_transactions_total",
		"gopay_transaction_amount_paisa_total",
		"gopay_sync_requests_total",
		"gopay_sync_duration_seconds",
		"gopay_sync_transactions_accepted_total",
		"gopay_sync_transactions_rejected_total",
		"gopay_sync_transactions_duplicate_total",
		"gopay_float_system_reserve_paisa",
		"gopay_float_escrow_balance_paisa",
		"gopay_float_invariant_drift_paisa",
		"gopay_blacklist_cache_hits_total",
		"gopay_blacklist_cache_misses_total",
		"gopay_blacklist_active_count",
		"gopay_job_queue_depth",
		"gopay_jobs_processed_total",
		"gopay_active_cards_count",
		"gopay_active_merchants_count",
		"gopay_active_terminals_count",
		"gopay_active_agents_count",
		"gopay_settlements_total",
		"gopay_settlement_amount_paisa_total",
		"gopay_clearing_age_seconds",
	}

	for _, name := range expected {
		if !registered[name] {
			t.Errorf("metric %q not found in registry", name)
		}
	}
}

func TestCollectorNew(t *testing.T) {
	c := NewCollector(nil, 30*time.Second)
	if c == nil {
		t.Fatal("expected non-nil collector")
	}
	if c.interval != 30*time.Second {
		t.Fatalf("expected 30s interval, got %v", c.interval)
	}
}
