package controllers

import (
	"net/http"
	"time"

	"github.com/your-username/car-rental/internal/repositories"
	"github.com/your-username/car-rental/internal/utils"
)

type AdminReportsController struct {
	payRepo *repositories.PaymentRepo
}

func NewAdminReportsController(p *repositories.PaymentRepo) *AdminReportsController {
	return &AdminReportsController{payRepo: p}
}

func (a *AdminReportsController) Revenue(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	fromStr := q.Get("from")
	toStr := q.Get("to")
	if fromStr == "" || toStr == "" {
		utils.WriteJSON(w, 400, "from & to required (YYYY-MM-DD)", nil)
		return
	}
	from, err1 := time.Parse("2006-01-02", fromStr)
	to, err2 := time.Parse("2006-01-02", toStr)
	if err1 != nil || err2 != nil {
		utils.WriteJSON(w, 400, "invalid date format", nil)
		return
	}
	total, err := a.payRepo.SumCompletedBetween(r.Context(), from, to.Add(24*time.Hour-1))
	if err != nil { utils.WriteJSON(w, 500, err.Error(), nil); return }
	utils.WriteJSON(w, 200, "ok", map[string]any{"from": fromStr, "to": toStr, "total_revenue": total})
}
