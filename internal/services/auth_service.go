package services

import (
	"context"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/your-username/car-rental/internal/config"
	"github.com/your-username/car-rental/internal/models"
	"github.com/your-username/car-rental/internal/repositories"
	"github.com/your-username/car-rental/internal/utils"
)

type AuthService struct {
	cfg      *config.Config
	userRepo *repositories.UserRepo
}

func NewAuthService(cfg *config.Config, ur *repositories.UserRepo) *AuthService {
	return &AuthService{cfg: cfg, userRepo: ur}
}

func (s *AuthService) Register(ctx context.Context, name, email, password string) (*models.User, error) {
	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &models.User{Name: name, Email: email, PasswordHash: hash, Role: "user"}
	if err := s.userRepo.Create(ctx, u); err != nil {
		return nil, err
	}
	return s.userRepo.GetByEmail(ctx, email)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, string, error) {
	u, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", "", errors.New("invalid credentials")
	}
	if !utils.CheckPasswordHash(u.PasswordHash, password) {
		return "", "", errors.New("invalid credentials")
	}

	accessExp := time.Now().Add(time.Duration(s.cfg.JWTExpireMinutes) * time.Minute)
	claims := jwt.MapClaims{
		"sub":  u.ID,
		"role": u.Role,
		"exp":  accessExp.Unix(),
		"iat":  time.Now().Unix(),
	}
	tkn := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	access, err := tkn.SignedString([]byte(s.cfg.JWTSecret))
	if err != nil {
		return "", "", err
	}

	refreshExp := time.Now().Add(7 * 24 * time.Hour)
	rclaims := jwt.MapClaims{
		"sub":  u.ID,
		"type": "refresh",
		"exp":  refreshExp.Unix(),
		"iat":  time.Now().Unix(),
	}
	rt := jwt.NewWithClaims(jwt.SigningMethodHS256, rclaims)
	refresh, err := rt.SignedString([]byte(s.cfg.JWTSecret))
	return access, refresh, err
}
