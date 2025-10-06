package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/your-username/car-rental/internal/models"
	"github.com/your-username/car-rental/internal/repositories"
	"github.com/your-username/car-rental/internal/services"
	"github.com/your-username/car-rental/internal/utils"
)

type CarsController struct {
	repo *repositories.CarsRepo
	svc  *services.CarsService
}

func NewCarsController(repo *repositories.CarsRepo, svc *services.CarsService) *CarsController {
	return &CarsController{repo: repo, svc: svc}
}

func (c *CarsController) Create(w http.ResponseWriter, r *http.Request) {
	var req struct {
		CategoryID   string  `json:"category_id"`
		LicensePlate string  `json:"license_plate"`
		Brand        string  `json:"brand"`
		Model        *string `json:"model"`
		Year         *int    `json:"year"`
		PricePerDay  float64 `json:"price_per_day"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, "invalid json", nil)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	err := c.repo.Create(ctx, &models.Car{
		CategoryID:   req.CategoryID,
		LicensePlate: req.LicensePlate,
		Brand:        req.Brand,
		Model:        req.Model,
		Year:         req.Year,
		PricePerDay:  req.PricePerDay,
	})
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, "created", nil)
}

func (c *CarsController) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var status *string
	var cat *string
	if s := q.Get("status"); s != "" {
		status = &s
	}
	if cid := q.Get("category_id"); cid != "" {
		cat = &cid
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	items, err := c.repo.List(ctx, status, cat)
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	utils.WriteJSON(w, http.StatusOK, "ok", items)
}

func (c *CarsController) Get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	item, err := c.repo.Get(ctx, id)
	if err != nil {
		utils.WriteJSON(w, http.StatusNotFound, "not found", nil)
		return
	}
	utils.WriteJSON(w, http.StatusOK, "ok", item)
}

func (c *CarsController) Update(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		CategoryID   string  `json:"category_id"`
		LicensePlate string  `json:"license_plate"`
		Brand        string  `json:"brand"`
		Model        *string `json:"model"`
		Year         *int    `json:"year"`
		PricePerDay  float64 `json:"price_per_day"`
		Status       string  `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, "invalid json", nil)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	err := c.repo.Update(ctx, id, &models.Car{
		CategoryID:   req.CategoryID,
		LicensePlate: req.LicensePlate,
		Brand:        req.Brand,
		Model:        req.Model,
		Year:         req.Year,
		PricePerDay:  req.PricePerDay,
		Status:       req.Status,
	})
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	utils.WriteJSON(w, http.StatusOK, "updated", nil)
}

func (c *CarsController) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	if err := c.repo.Delete(ctx, id); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	utils.WriteJSON(w, http.StatusOK, "deleted", nil)
}

func (c *CarsController) ListAvailable(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	startStr := q.Get("start_date")
	endStr := q.Get("end_date")

	if startStr == "" || endStr == "" {
		utils.WriteJSON(w, http.StatusBadRequest, "start_date and end_date are required (YYYY-MM-DD)", nil)
		return
	}
	start, err1 := time.Parse("2006-01-02", startStr)
	end, err2 := time.Parse("2006-01-02", endStr)
	if err1 != nil || err2 != nil {
		utils.WriteJSON(w, http.StatusBadRequest, "invalid date format", nil)
		return
	}

	var cat *string
	if cid := q.Get("category_id"); cid != "" {
		cat = &cid
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	items, err := c.svc.ListAvailable(ctx, start, end, cat)
	if err != nil {
		utils.WriteJSON(w, http.StatusInternalServerError, err.Error(), nil)
		return
	}
	utils.WriteJSON(w, http.StatusOK, "ok", items)
}
