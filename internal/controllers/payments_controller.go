package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/your-username/car-rental/internal/services"
	"github.com/your-username/car-rental/internal/utils"
)

type PaymentController struct {
	svc *services.PaymentService
}

func NewPaymentController(s *services.PaymentService) *PaymentController { return &PaymentController{svc: s} }

func (p *PaymentController) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RentalID string  `json:"rental_id"`
		Amount   float64 `json:"amount"`
		Method   string  `json:"method"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { utils.WriteJSON(w, 400, "invalid json", nil); return }
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second); defer cancel()
	if err := p.svc.Create(ctx, req.RentalID, req.Amount, req.Method); err != nil { utils.WriteJSON(w, 400, err.Error(), nil); return }
	utils.WriteJSON(w, 201, "created", nil)
}

func (p *PaymentController) WebhookMock(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RentalID string  `json:"rental_id"`
		Amount   float64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil { utils.WriteJSON(w, 400, "invalid json", nil); return }
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second); defer cancel()
	if err := p.svc.WebhookMock(ctx, req.RentalID, req.Amount); err != nil { utils.WriteJSON(w, 400, err.Error(), nil); return }
	utils.WriteJSON(w, 200, "ok", map[string]any{"webhook":"processed"})
}
