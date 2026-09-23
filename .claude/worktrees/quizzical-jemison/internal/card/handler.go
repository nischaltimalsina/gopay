package card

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
	mux.HandleFunc("GET /api/v1/cards", h.list)
	mux.HandleFunc("GET /api/v1/cards/{uid}", h.getByUID)
	mux.HandleFunc("GET /api/v1/card-types", h.listCardTypes)
	mux.HandleFunc("POST /api/v1/topup", h.topUp)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	filter := ListCardsFilter{
		Status: r.URL.Query().Get("status"),
	}
	if v := r.URL.Query().Get("card_type_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			filter.CardTypeID = id
		}
	}
	if v := r.URL.Query().Get("agent_id"); v != "" {
		id, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			filter.AgentID = id
		}
	}

	cards, err := h.svc.List(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list cards")
		return
	}
	writeJSON(w, http.StatusOK, cards)
}

func (h *Handler) getByUID(w http.ResponseWriter, r *http.Request) {
	uid := r.PathValue("uid")
	if uid == "" {
		writeError(w, http.StatusBadRequest, "card uid is required")
		return
	}

	card, err := h.svc.GetByUID(r.Context(), uid)
	if err != nil {
		writeError(w, http.StatusNotFound, "card not found")
		return
	}
	writeJSON(w, http.StatusOK, card)
}

func (h *Handler) listCardTypes(w http.ResponseWriter, r *http.Request) {
	types, err := h.svc.ListCardTypes(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to list card types")
		return
	}
	writeJSON(w, http.StatusOK, types)
}

func (h *Handler) topUp(w http.ResponseWriter, r *http.Request) {
	var req TopUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.svc.TopUpCard(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
