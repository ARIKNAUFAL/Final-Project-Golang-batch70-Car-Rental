package services

import (
	"context"
	"time"

	"github.com/your-username/car-rental/internal/models"
	"github.com/your-username/car-rental/internal/repositories"
)

type PaymentService struct {
	repo *repositories.PaymentRepo
}

func NewPaymentService(r *repositories.PaymentRepo) *PaymentService { return &PaymentService{repo: r} }

func (s *PaymentService) Create(ctx context.Context, rentalID string, amount float64, method string) error {
	return s.repo.Create(ctx, &models.Payment{
		RentalID: rentalID,
		Amount:   amount,
		Method:   method,
		Status:   "pending",
		PaidAt:   nil,
	})
}

func (s *PaymentService) WebhookMock(ctx context.Context, rentalID string, amount float64) error {
	now := time.Now()
	return s.repo.Create(ctx, &models.Payment{
		RentalID: rentalID,
		Amount:   amount,
		Method:   "bank_transfer",
		Status:   "completed",
		PaidAt:   &now,
	})
}
