package settlement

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
	mux.HandleFunc("POST /api/v1/settlements/calculate", h.calculate)
	mux.HandleFunc("GET /api/v1/settlements", h.listByStatus)
	mux.HandleFunc("GET /api/v1/settlements/{id}", h.getByID)
	mux.HandleFunc("POST /api/v1/settlements/{id}/approve", h.approve)
	mux.HandleFunc("POST /api/v1/settlements/{id}/pay", h.markPaid)
	mux.HandleFunc("POST /api/v1/settlements/{id}/fail", h.markFailed)
	mux.HandleFunc("GET /api/v1/merchants/{merchantID}/settlements", h.listByMerchant)
	mux.HandleFunc("GET /api/v1/merchants/{merchantID}/settlement-summary", h.merchantSummary)

	// Bank settlement file endpoints
	mux.HandleFunc("POST /api/v1/settlement-files/generate", h.generateFile)
	mux.HandleFunc("GET /api/v1/settlement-files", h.listFiles)
	mux.HandleFunc("GET /api/v1/settlement-files/{id}", h.getFile)
	mux.HandleFunc("POST /api/v1/settlement-files/{id}/sent", h.markFileSent)
	mux.HandleFunc("POST /api/v1/settlement-files/{id}/confirm", h.confirmBankPayment)
}

func (h *Handler) calculate(w http.ResponseWriter, r *http.Request) {
	var req CalculateSettlementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	settlement, err := h.svc.CalculateSettlement(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, settlement)
}

func (h *Handler) listByStatus(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	settlements, err := h.svc.ListByStatus(r.Context(), status)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list settlements")
		return
	}
	writeJSON(w, http.StatusOK, settlements)
}

func (h *Handler) getByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid settlement id")
		return
	}

	settlement, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "settlement not found")
		return
	}
	writeJSON(w, http.StatusOK, settlement)
}

func (h *Handler) approve(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid settlement id")
		return
	}

	var req ApproveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.ApproveSettlement(r.Context(), id, req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "approved"})
}

func (h *Handler) markPaid(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid settlement id")
		return
	}

	if err := h.svc.MarkSettlementPaid(r.Context(), id); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "paid"})
}

func (h *Handler) listByMerchant(w http.ResponseWriter, r *http.Request) {
	merchantID, err := strconv.ParseInt(r.PathValue("merchantID"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid merchant id")
		return
	}

	status := r.URL.Query().Get("status")
	settlements, err := h.svc.ListByMerchant(r.Context(), merchantID, status)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list settlements")
		return
	}
	writeJSON(w, http.StatusOK, settlements)
}

func (h *Handler) merchantSummary(w http.ResponseWriter, r *http.Request) {
	merchantID, err := strconv.ParseInt(r.PathValue("merchantID"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid merchant id")
		return
	}

	summary, err := h.svc.GetMerchantSummary(r.Context(), merchantID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get settlement summary")
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (h *Handler) markFailed(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid settlement id")
		return
	}

	var req MarkSettlementFailedRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.MarkSettlementFailed(r.Context(), id, req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "failed"})
}

func (h *Handler) generateFile(w http.ResponseWriter, r *http.Request) {
	file, csvData, err := h.svc.GenerateBankFile(r.Context())
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"file":     file,
		"csv_size": len(csvData),
	})
}

func (h *Handler) listFiles(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	files, err := h.svc.ListSettlementFiles(r.Context(), status)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list settlement files")
		return
	}
	writeJSON(w, http.StatusOK, files)
}

func (h *Handler) getFile(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid file id")
		return
	}

	file, err := h.svc.GetSettlementFile(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, "settlement file not found")
		return
	}
	writeJSON(w, http.StatusOK, file)
}

func (h *Handler) markFileSent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid file id")
		return
	}

	if err := h.svc.MarkFileSent(r.Context(), id); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "sent"})
}

func (h *Handler) confirmBankPayment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid file id")
		return
	}

	var req ConfirmBankPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.svc.ConfirmBankPayment(r.Context(), id, req); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "confirmed"})
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
