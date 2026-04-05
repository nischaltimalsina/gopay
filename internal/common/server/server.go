package server

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/doqett/go-payment/internal/agent"
	"github.com/doqett/go-payment/internal/audit"
	"github.com/doqett/go-payment/internal/auth"
	"github.com/doqett/go-payment/internal/blacklist"
	"github.com/doqett/go-payment/internal/cache"
	"github.com/doqett/go-payment/internal/card"
	"github.com/doqett/go-payment/internal/common/config"
	"github.com/doqett/go-payment/internal/compliance"
	"github.com/doqett/go-payment/internal/concession"
	"github.com/doqett/go-payment/internal/float"
	"github.com/doqett/go-payment/internal/fraud"
	"github.com/doqett/go-payment/internal/jobs"
	"github.com/doqett/go-payment/internal/merchant"
	"github.com/doqett/go-payment/internal/metrics"
	"github.com/doqett/go-payment/internal/middleware"
	"github.com/doqett/go-payment/internal/reporting"
	"github.com/doqett/go-payment/internal/settlement"
	syncpkg "github.com/doqett/go-payment/internal/sync"
	"github.com/doqett/go-payment/internal/terminal"
	"github.com/doqett/go-payment/internal/transaction"
)

type Server struct {
	cfg       *config.Config
	db        *sql.DB
	cache     *cache.Client // nil = no Redis cache
	scheduler *jobs.Scheduler
}

func New(cfg *config.Config, db *sql.DB) *Server {
	return &Server{cfg: cfg, db: db}
}

// SetCache enables Redis cache for hot-path lookups.
func (s *Server) SetCache(c *cache.Client) {
	s.cache = c
}

func (s *Server) Router() http.Handler {
	mux := http.NewServeMux()

	// Health endpoints
	mux.HandleFunc("GET /health", s.handleHealth)
	mux.HandleFunc("GET /ready", s.handleReady)

	// Prometheus metrics endpoint
	if s.cfg.MetricsEnabled {
		mux.Handle("GET /metrics", promhttp.Handler())

		collectInterval := time.Duration(s.cfg.MetricsCollectSec) * time.Second
		if collectInterval < 10*time.Second {
			collectInterval = 30 * time.Second
		}
		collector := metrics.NewCollector(s.db, collectInterval)
		collector.Start()
	}

	// Float ledger
	floatRepo := float.NewRepository(s.db)
	floatSvc := float.NewService(floatRepo)
	floatHandler := float.NewHandler(floatSvc)
	floatHandler.RegisterRoutes(mux)

	// Authentication & authorization
	jwtSecret := s.resolveJWTSecret()
	authRepo := auth.NewRepository(s.db)
	authSvc := auth.NewService(authRepo, jwtSecret)
	authHandler := auth.NewHandler(authSvc)
	authHandler.RegisterRoutes(mux)

	// Agent management
	agentRepo := agent.NewRepository(s.db)
	agentSvc := agent.NewService(agentRepo, floatRepo)
	agentHandler := agent.NewHandler(agentSvc)
	agentHandler.RegisterRoutes(mux)

	// Merchant management
	merchantRepo := merchant.NewRepository(s.db)
	merchantSvc := merchant.NewService(merchantRepo, floatRepo)
	merchantHandler := merchant.NewHandler(merchantSvc)
	merchantHandler.RegisterRoutes(mux)

	// Terminal management
	terminalRepo := terminal.NewRepository(s.db)
	terminalSvc := terminal.NewService(terminalRepo)
	terminalHandler := terminal.NewHandler(terminalSvc)
	terminalHandler.RegisterRoutes(mux)

	// Transaction management
	var macMasterKey []byte
	if s.cfg.MACMasterKeyHex != "" {
		var err error
		macMasterKey, err = hex.DecodeString(s.cfg.MACMasterKeyHex)
		if err != nil || len(macMasterKey) != 16 {
			slog.Warn("invalid MAC_MASTER_KEY_HEX, MAC verification disabled")
			macMasterKey = nil
		}
	}
	txnRepo := transaction.NewRepository(s.db)
	txnSvc := transaction.NewService(txnRepo, macMasterKey)
	txnHandler := transaction.NewHandler(txnSvc)
	txnHandler.RegisterRoutes(mux)

	// Card management
	cardRepo := card.NewRepository(s.db)
	cardSvc := card.NewService(cardRepo, agentSvc, floatSvc, floatRepo)
	cardHandler := card.NewHandler(cardSvc)
	cardHandler.RegisterRoutes(mux)

	// Blacklist management
	blacklistRepo := blacklist.NewRepository(s.db)
	blacklistSvc := blacklist.NewService(blacklistRepo, cardSvc)
	if s.cache != nil {
		blacklistSvc.SetCache(s.cache)
	}
	blacklistHandler := blacklist.NewHandler(blacklistSvc)
	blacklistHandler.RegisterRoutes(mux)

	// Sync engine
	syncRepo := syncpkg.NewRepository(s.db)
	syncOpts := []syncpkg.ServiceOption{
		syncpkg.WithEnvironment(s.cfg.Environment),
	}
	if macMasterKey != nil {
		syncOpts = append(syncOpts, syncpkg.WithMACKey(macMasterKey))
	}
	syncSvc := syncpkg.NewService(syncRepo, terminalSvc, txnSvc, blacklistSvc, syncOpts...)
	syncHandler := syncpkg.NewHandler(syncSvc)
	syncHandler.RegisterRoutes(mux)

	// Settlement
	settlementRepo := settlement.NewRepository(s.db)
	settlementSvc := settlement.NewService(settlementRepo)
	settlementHandler := settlement.NewHandler(settlementSvc)
	settlementHandler.RegisterRoutes(mux)

	// Compliance (float invariant monitoring)
	complianceRepo := compliance.NewRepository(s.db)
	complianceSvc := compliance.NewService(complianceRepo, floatSvc)
	complianceSvc.SetAlertThreshold(s.cfg.FloatAlertThreshold)
	complianceHandler := compliance.NewHandler(complianceSvc)
	complianceHandler.RegisterRoutes(mux)

	// Audit log
	auditRepo := audit.NewRepository(s.db)
	auditSvc := audit.NewService(auditRepo)
	auditHandler := audit.NewHandler(auditSvc)
	auditHandler.RegisterRoutes(mux)

	// Concession rules engine
	concessionRepo := concession.NewRepository(s.db)
	concessionSvc := concession.NewService(concessionRepo)
	concessionHandler := concession.NewHandler(concessionSvc)
	concessionHandler.RegisterRoutes(mux)

	// Reporting & NRB compliance
	reportingRepo := reporting.NewRepository(s.db)
	reportingSvc := reporting.NewService(reportingRepo, floatSvc)
	reportingHandler := reporting.NewHandler(reportingSvc)
	reportingHandler.RegisterRoutes(mux)

	// Fraud detection
	fraudRepo := fraud.NewRepository(s.db)
	fraudSvc := fraud.NewService(fraudRepo)
	fraudHandler := fraud.NewHandler(fraudSvc)
	fraudHandler.RegisterRoutes(mux)

	// Job scheduler (daily settlement, compliance, fraud detection)
	s.scheduler = jobs.NewSchedulerWithDB(s.db)

	settlementTimeout := time.Duration(s.cfg.SchedulerSettlementTimeoutMin) * time.Minute
	if settlementTimeout <= 0 {
		settlementTimeout = 10 * time.Minute
	}
	s.scheduler.Register("daily_settlement", 24*time.Hour, settlementTimeout, func(ctx context.Context) error {
		cutoff := time.Now().UTC()
		_, err := settlementSvc.RunDailySettlement(ctx, cutoff, settlement.DefaultFeeRateBps)
		return err
	})

	complianceTimeout := time.Duration(s.cfg.SchedulerComplianceTimeoutMin) * time.Minute
	if complianceTimeout <= 0 {
		complianceTimeout = 5 * time.Minute
	}
	s.scheduler.Register("compliance_check", 1*time.Hour, complianceTimeout, func(ctx context.Context) error {
		_, err := complianceSvc.RunInvariantCheck(ctx)
		return err
	})

	fraudTimeout := time.Duration(s.cfg.SchedulerFraudTimeoutMin) * time.Minute
	if fraudTimeout <= 0 {
		fraudTimeout = 5 * time.Minute
	}
	s.scheduler.Register("fraud_detection", 6*time.Hour, fraudTimeout, func(ctx context.Context) error {
		_, err := fraudSvc.RunAllChecks(ctx,
			s.cfg.FraudCounterGapThreshold,
			s.cfg.FraudSilentDaysThreshold,
			s.cfg.FraudVelocityWindowMin,
			s.cfg.FraudVelocityTxnThreshold,
			s.cfg.FraudVelocityAmtThreshold,
		)
		return err
	})

	// Apply middleware chain: correlation ID → request logging → metrics → auth
	return middleware.Chain(mux,
		middleware.CorrelationID,
		middleware.RequestLogger,
		middleware.Metrics,
		auth.Middleware(jwtSecret),
	)
}

// resolveJWTSecret returns the JWT signing secret. In production, JWT_SECRET must be set.
// In development, a random secret is generated (tokens won't survive restarts).
func (s *Server) resolveJWTSecret() []byte {
	if s.cfg.JWTSecret != "" {
		return []byte(s.cfg.JWTSecret)
	}
	if s.cfg.Environment != "development" {
		slog.Error("JWT_SECRET is required in non-development environments")
	}
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		slog.Error("failed to generate random JWT secret", "error", err.Error())
		return []byte("insecure-dev-fallback-do-not-use")
	}
	slog.Warn("using random JWT secret (tokens won't survive restarts), set JWT_SECRET for production")
	return secret
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status":    "ok",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}

// StartScheduler begins running scheduled background jobs.
func (s *Server) StartScheduler() {
	if s.scheduler != nil {
		s.scheduler.Start()
	}
}

// StopScheduler gracefully stops all scheduled jobs.
func (s *Server) StopScheduler() {
	if s.scheduler != nil {
		s.scheduler.Stop()
	}
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	if err := s.db.PingContext(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]any{
			"status": "not ready",
			"error":  "database unavailable",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ready",
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
