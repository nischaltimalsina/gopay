package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// HTTP metrics
var (
	HTTPRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "http_requests_total",
		Help:      "Total HTTP requests by method, path, and status code.",
	}, []string{"method", "path", "status"})

	HTTPRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "gopay",
		Name:      "http_request_duration_seconds",
		Help:      "HTTP request latency in seconds.",
		Buckets:   []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
	}, []string{"method", "path"})
)

// Transaction metrics
var (
	TransactionsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "transactions_total",
		Help:      "Total transactions processed by type and status.",
	}, []string{"type", "status"})

	TransactionAmountTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "transaction_amount_paisa_total",
		Help:      "Total transaction amount in paisa by type.",
	}, []string{"type"})
)

// Sync metrics
var (
	SyncRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "sync_requests_total",
		Help:      "Total sync requests by result (success, rejected).",
	}, []string{"result"})

	SyncDuration = promauto.NewHistogram(prometheus.HistogramOpts{
		Namespace: "gopay",
		Name:      "sync_duration_seconds",
		Help:      "Sync request processing duration in seconds.",
		Buckets:   []float64{0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30},
	})

	SyncTransactionsAccepted = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "sync_transactions_accepted_total",
		Help:      "Total transactions accepted during sync.",
	})

	SyncTransactionsRejected = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "sync_transactions_rejected_total",
		Help:      "Total transactions rejected during sync.",
	})

	SyncTransactionsDuplicate = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "sync_transactions_duplicate_total",
		Help:      "Total duplicate transactions detected during sync.",
	})
)

// Float metrics
var (
	FloatSystemReserve = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "gopay",
		Name:      "float_system_reserve_paisa",
		Help:      "Current system reserve balance in paisa.",
	})

	FloatEscrowBalance = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "gopay",
		Name:      "float_escrow_balance_paisa",
		Help:      "Current escrow balance in paisa.",
	})

	FloatInvariantDrift = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "gopay",
		Name:      "float_invariant_drift_paisa",
		Help:      "Difference between card balances sum and system reserve (should be 0).",
	})
)

// Blacklist metrics
var (
	BlacklistCacheHits = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "blacklist_cache_hits_total",
		Help:      "Blacklist cache hits (Redis).",
	})

	BlacklistCacheMisses = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "blacklist_cache_misses_total",
		Help:      "Blacklist cache misses (fell through to PostgreSQL).",
	})

	BlacklistActiveCount = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "gopay",
		Name:      "blacklist_active_count",
		Help:      "Number of currently blacklisted cards.",
	})
)

// Job queue metrics
var (
	JobQueueDepth = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: "gopay",
		Name:      "job_queue_depth",
		Help:      "Number of pending jobs by type.",
	}, []string{"job_type"})

	JobsProcessedTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "jobs_processed_total",
		Help:      "Total jobs processed by type and result.",
	}, []string{"job_type", "result"})
)

// Entity gauges
var (
	ActiveCardsCount = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "gopay",
		Name:      "active_cards_count",
		Help:      "Number of active cards in the system.",
	})

	ActiveMerchantsCount = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "gopay",
		Name:      "active_merchants_count",
		Help:      "Number of active merchants.",
	})

	ActiveTerminalsCount = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "gopay",
		Name:      "active_terminals_count",
		Help:      "Number of active terminals.",
	})

	ActiveAgentsCount = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "gopay",
		Name:      "active_agents_count",
		Help:      "Number of active agents.",
	})
)

// Settlement metrics
var (
	SettlementsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "settlements_total",
		Help:      "Total settlements by status.",
	}, []string{"status"})

	SettlementAmountTotal = promauto.NewCounter(prometheus.CounterOpts{
		Namespace: "gopay",
		Name:      "settlement_amount_paisa_total",
		Help:      "Total settlement net amount in paisa.",
	})

	ClearingAgeSeconds = promauto.NewGauge(prometheus.GaugeOpts{
		Namespace: "gopay",
		Name:      "clearing_age_seconds",
		Help:      "Age of the oldest uncleared entry in seconds.",
	})
)
