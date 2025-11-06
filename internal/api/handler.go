package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/AsryanAA/wallet_service/internal/models"
	"github.com/AsryanAA/wallet_service/internal/service"
)

type Handler struct {
	svc *service.WalletService
}

func NewHandler(s *service.WalletService) *Handler {
	return &Handler{svc: s}
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()

	r.Post("/api/v1/wallet", h.postOp)
	r.Get("/api/v1/wallets/{id}", h.getBalance)

	return r
}

func (h *Handler) postOp(w http.ResponseWriter, r *http.Request) {
	var err error

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	body, _ := io.ReadAll(r.Body)

	var req models.OperationRequest
	if err = json.Unmarshal(body, &req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	var balance int64
	if balance, err = h.svc.Apply(ctx, req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(map[string]interface{}{"balance": balance}); err != nil {
		return
	}
}

func (h *Handler) getBalance(w http.ResponseWriter, r *http.Request) {
	var err error

	idStr := chi.URLParam(r, "id")

	var id uuid.UUID
	if id, err = uuid.Parse(idStr); err != nil {
		http.Error(w, "invalid uuid", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	var balance int64
	if balance, err = h.svc.Get(ctx, id); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err = json.NewEncoder(w).Encode(map[string]interface{}{"balance": balance}); err != nil {
		return
	}
}
