package services

import (
	"context"
	"time"

	"github.com/your-username/car-rental/internal/models"
	"github.com/your-username/car-rental/internal/repositories"
)

type CarsService struct {
	repo       *repositories.CarsRepo
	rentalRepo *repositories.RentalRepo
}

func NewCarsService(cr *repositories.CarsRepo, rr *repositories.RentalRepo) *CarsService {
	return &CarsService{repo: cr, rentalRepo: rr}
}

func (s *CarsService) ListAvailable(ctx context.Context, start, end time.Time, categoryID *string) ([]models.Car, error) {
	var status *string
	items, err := s.repo.List(ctx, status, categoryID)
	if err != nil {
		return nil, err
	}
	out := make([]models.Car, 0, len(items))
	for _, c := range items {
		overlap, err := s.rentalRepo.Overlaps(ctx, c.ID, start, end)
		if err != nil {
			return nil, err
		}
		if !overlap && c.Status == "available" {
			out = append(out, c)
		}
	}
	return out, nil
}
