package routes

import (
	"encoding/json"
	"net/http"

	"github.com/jmoiron/sqlx"
	"github.com/your-username/car-rental/internal/config"
	"github.com/your-username/car-rental/internal/controllers"
	"github.com/your-username/car-rental/internal/middlewares"
	"github.com/your-username/car-rental/internal/models"
	"github.com/your-username/car-rental/internal/repositories"
	"github.com/your-username/car-rental/internal/services"
	"github.com/your-username/car-rental/internal/utils"
)

func SetupRouter(db *sqlx.DB, cfg *config.Config) http.Handler {
	mux := http.NewServeMux()

	ur := repositories.NewUserRepo(db)
	as := services.NewAuthService(cfg, ur)
	ac := controllers.NewAuthController(as)

	// Cars
	carsRepo := repositories.NewCarsRepo(db)
	rentalRepo := repositories.NewRentalRepo(db)
	carsSvc := services.NewCarsService(carsRepo, rentalRepo)
	carsCtl := controllers.NewCarsController(carsRepo, carsSvc)

	// Rentals
	rs := services.NewRentalService(db, rentalRepo, carsRepo)
	rc := controllers.NewRentalController(rs)

	// Categories (Basic Auth protected)
	catrepo := repositories.NewCategoryRepo(db)

	// Payments & Reports
	payRepo := repositories.NewPaymentRepo(db)
	paySvc := services.NewPaymentService(payRepo)
	payCtl := controllers.NewPaymentController(paySvc)
	reportCtl := controllers.NewAdminReportsController(payRepo)

	// Public auth
	mux.HandleFunc("POST /api/users/register", ac.Register)
	mux.HandleFunc("POST /api/users/login", ac.Login)

	// Public cars list & available
	mux.HandleFunc("GET /api/cars", carsCtl.List)
	mux.HandleFunc("GET /api/cars/{id}", carsCtl.Get)
	mux.HandleFunc("GET /api/cars/available", carsCtl.ListAvailable)

	// Admin cars CRUD (JWT + role=admin)
	adminCars := http.NewServeMux()
	adminCars.HandleFunc("POST /api/cars", carsCtl.Create)
	adminCars.HandleFunc("PUT /api/cars/{id}", carsCtl.Update)
	adminCars.HandleFunc("DELETE /api/cars/{id}", carsCtl.Delete)
	mux.Handle("/", middlewares.JWTAuth(cfg, middlewares.RequireRole("admin", adminCars)))

	// Rentals (JWT)
	mux.Handle("POST /api/rentals", middlewares.JWTAuth(cfg, http.HandlerFunc(rc.Create)))
	mux.Handle("GET /api/rentals", middlewares.JWTAuth(cfg, http.HandlerFunc(rc.ListMine)))
	mux.Handle("GET /api/rentals/{id}", middlewares.JWTAuth(cfg, http.HandlerFunc(rc.Get)))
	mux.Handle("PUT /api/rentals/{id}/return", middlewares.JWTAuth(cfg, http.HandlerFunc(rc.Return)))
	mux.Handle("PUT /api/rentals/{id}/cancel", middlewares.JWTAuth(cfg, http.HandlerFunc(rc.Cancel)))

	// Categories CRUD (Basic Auth)
	mux.Handle("POST /api/categories", middlewares.BasicAuth(cfg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name        string  `json:"name"`
			Description *string `json:"description"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil { utils.WriteJSON(w, 400, "invalid json", nil); return }
		if err := catrepo.Create(r.Context(), &models.CarCategory{Name: req.Name, Description: req.Description}); err != nil { utils.WriteJSON(w, 400, err.Error(), nil); return }
		utils.WriteJSON(w, 201, "created", nil)
	})))

	mux.Handle("GET /api/categories", middlewares.BasicAuth(cfg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		items, err := catrepo.List(r.Context())
		if err != nil { utils.WriteJSON(w, 500, err.Error(), nil); return }
		utils.WriteJSON(w, 200, "ok", items)
	})))

	mux.Handle("GET /api/categories/{id}", middlewares.BasicAuth(cfg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		item, err := catrepo.Get(r.Context(), id)
		if err != nil { utils.WriteJSON(w, 404, "not found", nil); return }
		utils.WriteJSON(w, 200, "ok", item)
	})))

	mux.Handle("PUT /api/categories/{id}", middlewares.BasicAuth(cfg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		var req struct {
			Name        string  `json:"name"`
			Description *string `json:"description"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil { utils.WriteJSON(w, 400, "invalid json", nil); return }
		if err := catrepo.Update(r.Context(), id, &models.CarCategory{Name: req.Name, Description: req.Description}); err != nil { utils.WriteJSON(w, 400, err.Error(), nil); return }
		utils.WriteJSON(w, 200, "updated", nil)
	})))

	mux.Handle("DELETE /api/categories/{id}", middlewares.BasicAuth(cfg, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if err := catrepo.Delete(r.Context(), id); err != nil { utils.WriteJSON(w, 400, err.Error(), nil); return }
		utils.WriteJSON(w, 200, "deleted", nil)
	})))

	// Payments (JWT) & Webhook (public mock)
	mux.Handle("POST /api/payments", middlewares.JWTAuth(cfg, http.HandlerFunc(payCtl.Create)))
	mux.HandleFunc("POST /api/payments/webhook-mock", payCtl.WebhookMock)

	// Admin Reports (JWT role=admin)
	mux.Handle("/api/admin/reports/revenue", middlewares.JWTAuth(cfg, middlewares.RequireRole("admin", http.HandlerFunc(reportCtl.Revenue))))

	return middlewares.Logging(mux)
}
