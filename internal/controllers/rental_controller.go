package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/your-username/car-rental/internal/middlewares"
	"github.com/your-username/car-rental/internal/services"
	"github.com/your-username/car-rental/internal/utils"
)

type RentalController struct{ svc *services.RentalService }

func NewRentalController(s *services.RentalService) *RentalController { return &RentalController{svc: s} }

func (c *RentalController) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CarID     string `json:"car_id"`
		StartDate string `json:"start_date"`
		EndDate   string `json:"end_date"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, "invalid json", nil)
		return
	}
	start, err1 := time.Parse("2006-01-02", req.StartDate)
	end, err2 := time.Parse("2006-01-02", req.EndDate)
	if err1 != nil || err2 != nil {
		utils.WriteJSON(w, http.StatusBadRequest, "invalid dates", nil)
		return
	}
	uid, _ := r.Context().Value(middlewares.UserIDKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	m, err := c.svc.CreateRental(ctx, uid, req.CarID, start, end)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, "created", m)
}

func (c *RentalController) ListMine(w http.ResponseWriter, r *http.Request) {
	uid, _ := r.Context().Value(middlewares.UserIDKey).(string)
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	items, err := c.svc.RentalRepo().ListByUser(ctx, uid)
	if err != nil { utils.WriteJSON(w, 500, err.Error(), nil); return }
	utils.WriteJSON(w, 200, "ok", items)
}

func (c *RentalController) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	item, err := c.svc.RentalRepo().GetByID(ctx, id)
	if err != nil { utils.WriteJSON(w, 404, "not found", nil); return }
	utils.WriteJSON(w, 200, "ok", item)
}

func (c *RentalController) Return(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := c.svc.ReturnRental(ctx, id); err != nil { utils.WriteJSON(w, 400, err.Error(), nil); return }
	utils.WriteJSON(w, 200, "returned", nil)
}

func (c *RentalController) Cancel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := c.svc.CancelRental(ctx, id); err != nil { utils.WriteJSON(w, 400, err.Error(), nil); return }
	utils.WriteJSON(w, 200, "cancelled", nil)
}
