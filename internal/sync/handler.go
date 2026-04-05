package sync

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
	mux.HandleFunc("POST /api/v1/sync", h.processSync)
	mux.HandleFunc("GET /api/v1/receivables", h.listReceivables)
	mux.HandleFunc("GET /api/v1/receivables/{merchantID}", h.getReceivable)
}

func (h *Handler) processSync(w http.ResponseWriter, r *http.Request) {
	var req SyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.svc.ProcessSync(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) listReceivables(w http.ResponseWriter, r *http.Request) {
	receivables, err := h.svc.ListReceivables(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list receivables")
		return
	}
	writeJSON(w, http.StatusOK, receivables)
}

func (h *Handler) getReceivable(w http.ResponseWriter, r *http.Request) {
	merchantID, err := strconv.ParseInt(r.PathValue("merchantID"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid merchant id")
		return
	}

	mr, err := h.svc.GetReceivable(r.Context(), merchantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get receivable")
		return
	}
	if mr == nil {
		writeError(w, http.StatusNotFound, "no receivable for this merchant")
		return
	}
	writeJSON(w, http.StatusOK, mr)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
