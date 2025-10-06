package services

import (
	"context"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/your-username/car-rental/internal/models"
	"github.com/your-username/car-rental/internal/repositories"
)

type RentalService struct {
	db         *sqlx.DB
	rentalRepo *repositories.RentalRepo
	carsRepo   *repositories.CarsRepo
}

func (s *RentalService) RentalRepo() *repositories.RentalRepo { return s.rentalRepo }


func NewRentalService(db *sqlx.DB, rr *repositories.RentalRepo, cr *repositories.CarsRepo) *RentalService {
	return &RentalService{db: db, rentalRepo: rr, carsRepo: cr}
}

func (s *RentalService) CreateRental(ctx context.Context, userID, carID string, start, end time.Time) (*models.Rental, error) {
	if end.Before(start) {
		return nil, errors.New("end_date must be >= start_date")
	}
	overlap, err := s.rentalRepo.Overlaps(ctx, carID, start, end)
	if err != nil {
		return nil, err
	}
	if overlap {
		return nil, errors.New("car is not available in the selected date range")
	}
	car, err := s.carsRepo.Get(ctx, carID)
	if err != nil {
		return nil, errors.New("car not found")
	}
	if car.Status != "available" {
		return nil, errors.New("car not available")
	}
	days := int(end.Sub(start).Hours()/24) + 1
	total := float64(days) * car.PricePerDay
	m := &models.Rental{
		UserID:     userID,
		CarID:      carID,
		StartDate:  start,
		EndDate:    end,
		TotalPrice: total,
		Status:     "active",
	}
	if err := s.rentalRepo.Create(ctx, m); err != nil {
		return nil, err
	}
	_ = s.carsRepo.MarkStatus(ctx, carID, "rented")
	return m, nil
}

func (s *RentalService) ReturnRental(ctx context.Context, rentalID string) error {
	r, err := s.rentalRepo.GetByID(ctx, rentalID)
	if err != nil {
		return err
	}
	if err := s.rentalRepo.UpdateStatus(ctx, rentalID, "completed"); err != nil {
		return err
	}
	return s.carsRepo.MarkStatus(ctx, r.CarID, "available")
}

func (s *RentalService) CancelRental(ctx context.Context, rentalID string) error {
	r, err := s.rentalRepo.GetByID(ctx, rentalID)
	if err != nil {
		return err
	}
	if err := s.rentalRepo.UpdateStatus(ctx, rentalID, "cancelled"); err != nil {
		return err
	}
	return s.carsRepo.MarkStatus(ctx, r.CarID, "available")
}
