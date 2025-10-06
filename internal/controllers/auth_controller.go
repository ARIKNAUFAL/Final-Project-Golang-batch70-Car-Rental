package controllers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/your-username/car-rental/internal/services"
	"github.com/your-username/car-rental/internal/utils"
)

type AuthController struct {
	auth *services.AuthService
}

func NewAuthController(a *services.AuthService) *AuthController { return &AuthController{auth: a} }

func (c *AuthController) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, "invalid json", nil)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, err := c.auth.Register(ctx, req.Name, req.Email, req.Password)
	if err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, err.Error(), nil)
		return
	}
	utils.WriteJSON(w, http.StatusCreated, "registered", map[string]interface{}{
		"id": u.ID, "name": u.Name, "email": u.Email, "role": u.Role,
	})
}

func (c *AuthController) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSON(w, http.StatusBadRequest, "invalid json", nil)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	access, refresh, err := c.auth.Login(ctx, req.Email, req.Password)
	if err != nil {
		utils.WriteJSON(w, http.StatusUnauthorized, err.Error(), nil)
		return
	}
	utils.WriteJSON(w, http.StatusOK, "ok", map[string]interface{}{
		"access_token":  access,
		"refresh_token": refresh,
		"expires_in":    60 * 60,
	})
}
