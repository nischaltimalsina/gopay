package compliance

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/compliance/check", h.runCheck)
	mux.HandleFunc("GET /api/v1/compliance/latest", h.getLatest)
	mux.HandleFunc("GET /api/v1/compliance/history", h.listHistory)
	mux.HandleFunc("GET /api/v1/compliance/alerts", h.getAlertCounts)
}

func (h *Handler) runCheck(w http.ResponseWriter, r *http.Request) {
	snapshot, err := h.svc.RunInvariantCheck(r.Context())
	if err != nil {
		slog.Error("compliance check failed", "error", err)
		http.Error(w, `{"error":"compliance check failed"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(snapshot)
}

func (h *Handler) getLatest(w http.ResponseWriter, r *http.Request) {
	snapshot, err := h.svc.GetLatest(r.Context())
	if err != nil {
		slog.Error("failed to get latest snapshot", "error", err)
		http.Error(w, `{"error":"failed to get latest snapshot"}`, http.StatusInternalServerError)
		return
	}
	if snapshot == nil {
		http.Error(w, `{"error":"no snapshots found"}`, http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(snapshot)
}

func (h *Handler) listHistory(w http.ResponseWriter, r *http.Request) {
	fromStr := r.URL.Query().Get("from")
	toStr := r.URL.Query().Get("to")
	limitStr := r.URL.Query().Get("limit")

	// If date range provided, use date range query
	if fromStr != "" && toStr != "" {
		from, err := time.Parse(time.DateOnly, fromStr)
		if err != nil {
			http.Error(w, `{"error":"invalid from date, use YYYY-MM-DD"}`, http.StatusBadRequest)
			return
		}
		to, err := time.Parse(time.DateOnly, toStr)
		if err != nil {
			http.Error(w, `{"error":"invalid to date, use YYYY-MM-DD"}`, http.StatusBadRequest)
			return
		}

		snapshots, err := h.svc.ListByDateRange(r.Context(), from, to)
		if err != nil {
			slog.Error("failed to list snapshots", "error", err)
			http.Error(w, `{"error":"failed to list snapshots"}`, http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(snapshots)
		return
	}

	// Default: return recent snapshots
	limit := 30
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 365 {
			limit = l
		}
	}

	snapshots, err := h.svc.ListRecent(r.Context(), limit)
	if err != nil {
		slog.Error("failed to list recent snapshots", "error", err)
		http.Error(w, `{"error":"failed to list snapshots"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(snapshots)
}

func (h *Handler) getAlertCounts(w http.ResponseWriter, r *http.Request) {
	counts, err := h.svc.GetAlertCounts(r.Context())
	if err != nil {
		slog.Error("failed to get alert counts", "error", err)
		http.Error(w, `{"error":"failed to get alert counts"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(counts)
}
