package fraud

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/fraud/alerts", h.listAlerts)
	mux.HandleFunc("GET /api/v1/fraud/alerts/counts", h.alertCounts)
	mux.HandleFunc("GET /api/v1/fraud/alerts/{id}", h.getAlert)
	mux.HandleFunc("POST /api/v1/fraud/alerts", h.createAlert)
	mux.HandleFunc("POST /api/v1/fraud/alerts/{id}/investigate", h.investigate)
	mux.HandleFunc("POST /api/v1/fraud/alerts/{id}/resolve", h.resolve)
	mux.HandleFunc("POST /api/v1/fraud/detect", h.runDetection)
}

func (h *Handler) listAlerts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := AlertFilter{
		AlertType: q.Get("type"),
		Severity:  q.Get("severity"),
		Status:    q.Get("status"),
		CardUID:   q.Get("card_uid"),
	}

	if tid := q.Get("terminal_id"); tid != "" {
		id, err := strconv.ParseInt(tid, 10, 64)
		if err == nil {
			f.TerminalID = &id
		}
	}
	if mid := q.Get("merchant_id"); mid != "" {
		id, err := strconv.ParseInt(mid, 10, 64)
		if err == nil {
			f.MerchantID = &id
		}
	}
	if lim := q.Get("limit"); lim != "" {
		if v, err := strconv.Atoi(lim); err == nil {
			f.Limit = v
		}
	}
	if off := q.Get("offset"); off != "" {
		if v, err := strconv.Atoi(off); err == nil {
			f.Offset = v
		}
	}

	alerts, err := h.svc.ListAlerts(r.Context(), f)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list alerts")
		return
	}
	writeJSON(w, http.StatusOK, alerts)
}

func (h *Handler) alertCounts(w http.ResponseWriter, r *http.Request) {
	counts, err := h.svc.GetAlertCounts(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get alert counts")
		return
	}
	writeJSON(w, http.StatusOK, counts)
}

func (h *Handler) getAlert(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alert id")
		return
	}

	alert, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "alert not found")
		return
	}
	writeJSON(w, http.StatusOK, alert)
}

func (h *Handler) createAlert(w http.ResponseWriter, r *http.Request) {
	var req CreateAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	alert, err := h.svc.CreateAlert(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, alert)
}

func (h *Handler) investigate(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alert id")
		return
	}

	if err := h.svc.InvestigateAlert(r.Context(), id); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "investigating"})
}

func (h *Handler) resolve(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid alert id")
		return
	}

	var req ResolveAlertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.ResolveAlert(r.Context(), id, req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": req.Status})
}

func (h *Handler) runDetection(w http.ResponseWriter, r *http.Request) {
	// Use zero values to trigger defaults for on-demand detection
	count, err := h.svc.RunAllChecks(r.Context(), 0, 0, 0, 0, 0)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "fraud detection failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":     "completed",
		"new_alerts": count,
	})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
