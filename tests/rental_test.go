package tests

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/go-sql-driver/mysql"
	"github.com/your-username/car-rental/internal/config"
	"github.com/your-username/car-rental/internal/routes"
)

func TestCreateRentalRequiresAuth(t *testing.T) {
	cfg := config.Load()
	dsn := "root:yourpassword@tcp(127.0.0.1:3306)/car_rental?parseTime=true"
	db, _ := sqlx.Open("mysql", dsn)
	h := routes.SetupRouter(db, cfg)

	w := httptest.NewRecorder()
	body := []byte(`{"car_id":"123","start_date":"2025-01-01","end_date":"2025-01-02"}`)
	req := httptest.NewRequest("POST", "/api/rentals", bytes.NewReader(body))
	h.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
}
