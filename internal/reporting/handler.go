package reporting

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// Handler provides HTTP endpoints for reporting and analytics.
type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	// NRB Reports
	mux.HandleFunc("POST /api/v1/reports/daily", h.generateDaily)
	mux.HandleFunc("POST /api/v1/reports/float-position", h.generateFloatPosition)
	mux.HandleFunc("GET /api/v1/reports", h.listReports)
	mux.HandleFunc("GET /api/v1/reports/{id}", h.getReport)
	mux.HandleFunc("POST /api/v1/reports/{id}/submit", h.markSubmitted)

	// Analytics
	mux.HandleFunc("GET /api/v1/analytics/transactions", h.transactionAnalytics)

	// Agent alerts
	mux.HandleFunc("GET /api/v1/alerts/agents", h.checkAgentAlerts)
}

func (h *Handler) generateDaily(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Date string `json:"date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	date, err := time.Parse(time.DateOnly, req.Date)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid date, use YYYY-MM-DD")
		return
	}

	report, err := h.svc.GenerateDailySummary(r.Context(), date)
	if err != nil {
		slog.Error("daily report generation failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to generate report")
		return
	}
	writeJSON(w, http.StatusCreated, report)
}

func (h *Handler) generateFloatPosition(w http.ResponseWriter, r *http.Request) {
	report, err := h.svc.GenerateFloatPositionReport(r.Context())
	if err != nil {
		slog.Error("float position report failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to generate report")
		return
	}
	writeJSON(w, http.StatusCreated, report)
}

func (h *Handler) listReports(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	reportType := q.Get("type")
	limit := 30
	if l := q.Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}

	reports, err := h.svc.ListReports(r.Context(), reportType, limit)
	if err != nil {
		slog.Error("failed to list reports", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to list reports")
		return
	}
	writeJSON(w, http.StatusOK, reports)
}

func (h *Handler) getReport(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid report ID")
		return
	}

	report, err := h.svc.GetReport(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}

func (h *Handler) markSubmitted(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid report ID")
		return
	}

	if err := h.svc.MarkReportSubmitted(r.Context(), id); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "submitted"})
}

func (h *Handler) transactionAnalytics(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fromStr := q.Get("from")
	toStr := q.Get("to")

	if fromStr == "" || toStr == "" {
		writeError(w, http.StatusBadRequest, "from and to date params required (YYYY-MM-DD)")
		return
	}

	from, err := time.Parse(time.DateOnly, fromStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid from date")
		return
	}
	to, err := time.Parse(time.DateOnly, toStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid to date")
		return
	}

	filter := AnalyticsFilter{
		PeriodStart: from,
		PeriodEnd:   to.Add(24 * time.Hour), // include the full end day
	}

	analytics, err := h.svc.GetTransactionAnalytics(r.Context(), filter)
	if err != nil {
		slog.Error("analytics query failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to get analytics")
		return
	}
	writeJSON(w, http.StatusOK, analytics)
}

func (h *Handler) checkAgentAlerts(w http.ResponseWriter, r *http.Request) {
	threshold := int64(500000) // default 5000 NPR
	if t := r.URL.Query().Get("threshold"); t != "" {
		if v, err := strconv.ParseInt(t, 10, 64); err == nil && v > 0 {
			threshold = v
		}
	}

	alerts, err := h.svc.CheckAgentAlerts(r.Context(), threshold)
	if err != nil {
		slog.Error("agent alert check failed", "error", err)
		writeError(w, http.StatusInternalServerError, "failed to check alerts")
		return
	}
	writeJSON(w, http.StatusOK, alerts)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
