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

func TestRegisterEndpoint(t *testing.T) {
	cfg := config.Load()
	dsn := "root:yourpassword@tcp(127.0.0.1:3306)/car_rental?parseTime=true"
	db, _ := sqlx.Open("mysql", dsn)

	h := routes.SetupRouter(db, cfg)
	w := httptest.NewRecorder()
	body := []byte(`{"name":"Test","email":"test@example.com","password":"pass1234"}`)
	req := httptest.NewRequest("POST", "/api/users/register", bytes.NewReader(body))
	h.ServeHTTP(w, req)

	if w.Code != http.StatusCreated && w.Code != http.StatusBadRequest {
		t.Fatalf("expected 201/400, got %d", w.Code)
	}
}
