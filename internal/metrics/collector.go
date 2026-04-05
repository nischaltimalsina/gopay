package metrics

import (
	"context"
	"database/sql"
	"log/slog"
	"time"
)

// Collector periodically queries the database to update gauge metrics.
type Collector struct {
	db       *sql.DB
	interval time.Duration
	stop     chan struct{}
}

// NewCollector creates a gauge collector that refreshes every interval.
func NewCollector(db *sql.DB, interval time.Duration) *Collector {
	return &Collector{
		db:       db,
		interval: interval,
		stop:     make(chan struct{}),
	}
}

// Start begins the periodic collection loop in a goroutine.
func (c *Collector) Start() {
	go func() {
		c.collect()
		ticker := time.NewTicker(c.interval)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c.collect()
			case <-c.stop:
				return
			}
		}
	}()
	slog.Info("metrics collector started", "interval", c.interval.String())
}

// Stop halts the periodic collection.
func (c *Collector) Stop() {
	close(c.stop)
}

func (c *Collector) collect() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Active entity counts
	c.queryGauge(ctx, "SELECT COUNT(*) FROM cards WHERE status = 'active'", ActiveCardsCount)
	c.queryGauge(ctx, "SELECT COUNT(*) FROM merchants WHERE status = 'active'", ActiveMerchantsCount)
	c.queryGauge(ctx, "SELECT COUNT(*) FROM terminals WHERE status = 'active'", ActiveTerminalsCount)
	c.queryGauge(ctx, "SELECT COUNT(*) FROM agents WHERE status = 'active'", ActiveAgentsCount)

	// Blacklist active count
	c.queryGauge(ctx, "SELECT COUNT(*) FROM blacklist WHERE removed_at IS NULL", BlacklistActiveCount)

	// Float positions
	c.queryGaugeFloat(ctx,
		"SELECT COALESCE(balance, 0) FROM float_accounts WHERE entity_type = 'system_reserve' LIMIT 1",
		FloatSystemReserve)
	c.queryGaugeFloat(ctx,
		"SELECT COALESCE(balance, 0) FROM float_accounts WHERE entity_type = 'escrow' LIMIT 1",
		FloatEscrowBalance)

	// Float invariant drift: SUM(card_balances) - system_reserve
	var cardSum, reserve float64
	if err := c.db.QueryRowContext(ctx, "SELECT COALESCE(SUM(balance), 0) FROM cards WHERE status = 'active'").Scan(&cardSum); err != nil {
		slog.Debug("metrics collect card sum failed", "error", err.Error())
	}
	if err := c.db.QueryRowContext(ctx, "SELECT COALESCE(balance, 0) FROM float_accounts WHERE entity_type = 'system_reserve' LIMIT 1").Scan(&reserve); err != nil {
		slog.Debug("metrics collect reserve failed", "error", err.Error())
	}
	FloatInvariantDrift.Set(cardSum - reserve)

	// Job queue depth by type
	rows, err := c.db.QueryContext(ctx,
		"SELECT job_type, COUNT(*) FROM jobs WHERE status = 'pending' GROUP BY job_type")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var jobType string
			var count float64
			if err := rows.Scan(&jobType, &count); err == nil {
				JobQueueDepth.WithLabelValues(jobType).Set(count)
			}
		}
	}

	// Clearing age (oldest uncleared entry)
	var clearingAge sql.NullFloat64
	err = c.db.QueryRowContext(ctx,
		"SELECT EXTRACT(EPOCH FROM (NOW() - MIN(created_at))) FROM float_ledger_entries WHERE entry_type = 'clearing' AND status = 'pending'").
		Scan(&clearingAge)
	if err == nil && clearingAge.Valid {
		ClearingAgeSeconds.Set(clearingAge.Float64)
	} else {
		ClearingAgeSeconds.Set(0)
	}
}

type gaugeSettable interface {
	Set(float64)
}

func (c *Collector) queryGauge(ctx context.Context, query string, g gaugeSettable) {
	var val float64
	if err := c.db.QueryRowContext(ctx, query).Scan(&val); err != nil {
		slog.Debug("metrics collect failed", "query", query, "error", err.Error())
		return
	}
	g.Set(val)
}

func (c *Collector) queryGaugeFloat(ctx context.Context, query string, g gaugeSettable) {
	c.queryGauge(ctx, query, g)
}
