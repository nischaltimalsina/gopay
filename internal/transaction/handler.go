package transaction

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
	mux.HandleFunc("POST /api/v1/transactions", h.record)
	mux.HandleFunc("GET /api/v1/transactions", h.list)
	mux.HandleFunc("GET /api/v1/transactions/{id}", h.get)
	mux.HandleFunc("POST /api/v1/transactions/{id}/synced", h.markSynced)
	mux.HandleFunc("POST /api/v1/transactions/{id}/dispute", h.markDisputed)
	mux.HandleFunc("POST /api/v1/transactions/verify-mac", h.verifyMAC)
	mux.HandleFunc("GET /api/v1/transactions/card/{cardUID}/counter", h.getLastCounter)
}

func (h *Handler) record(w http.ResponseWriter, r *http.Request) {
	var req RecordTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	txn, err := h.svc.RecordTransaction(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, txn)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := TransactionFilter{
		CardUID: q.Get("card_uid"),
		Status:  q.Get("status"),
	}
	if tid := q.Get("terminal_id"); tid != "" {
		id, err := strconv.ParseInt(tid, 10, 64)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid terminal_id")
			return
		}
		filter.TerminalID = &id
	}
	if l := q.Get("limit"); l != "" {
		limit, err := strconv.Atoi(l)
		if err == nil {
			filter.Limit = limit
		}
	}
	if o := q.Get("offset"); o != "" {
		offset, err := strconv.Atoi(o)
		if err == nil {
			filter.Offset = offset
		}
	}

	txns, err := h.svc.List(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list transactions")
		return
	}
	writeJSON(w, http.StatusOK, txns)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid transaction id")
		return
	}

	txn, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "transaction not found")
		return
	}
	writeJSON(w, http.StatusOK, txn)
}

func (h *Handler) markSynced(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid transaction id")
		return
	}

	if err := h.svc.MarkSynced(r.Context(), id); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "synced"})
}

func (h *Handler) markDisputed(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid transaction id")
		return
	}

	if err := h.svc.MarkDisputed(r.Context(), id); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "disputed"})
}

func (h *Handler) verifyMAC(w http.ResponseWriter, r *http.Request) {
	var req VerifyMACRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	valid, err := h.svc.VerifyTransactionMAC(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"valid": valid})
}

func (h *Handler) getLastCounter(w http.ResponseWriter, r *http.Request) {
	cardUID := r.PathValue("cardUID")
	if cardUID == "" {
		writeError(w, http.StatusBadRequest, "card UID is required")
		return
	}

	counter, err := h.svc.GetLastCounterForCard(r.Context(), cardUID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get counter")
		return
	}
	writeJSON(w, http.StatusOK, map[string]int64{"card_uid_last_counter": counter})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
