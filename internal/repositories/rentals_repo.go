package repositories

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/your-username/car-rental/internal/models"
)

type RentalRepo struct{ DB *sqlx.DB }

func NewRentalRepo(db *sqlx.DB) *RentalRepo { return &RentalRepo{DB: db} }

func (r *RentalRepo) Create(ctx context.Context, m *models.Rental) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO rentals (id, user_id, car_id, start_date, end_date, total_price, status) 
	VALUES (UUID(), ?, ?, ?, ?, ?, ?)`, m.UserID, m.CarID, m.StartDate, m.EndDate, m.TotalPrice, m.Status)
	return err
}

func (r *RentalRepo) GetByID(ctx context.Context, id string) (*models.Rental, error) {
	var m models.Rental
	if err := r.DB.GetContext(ctx, &m, `SELECT * FROM rentals WHERE id=?`, id); err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *RentalRepo) ListByUser(ctx context.Context, userID string) ([]models.Rental, error) {
	var items []models.Rental
	err := r.DB.SelectContext(ctx, &items, `SELECT * FROM rentals WHERE user_id=? ORDER BY created_at DESC`, userID)
	return items, err
}

func (r *RentalRepo) UpdateStatus(ctx context.Context, id string, status string) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE rentals SET status=?, updated_at=NOW() WHERE id=?`, status, id)
	return err
}

func (r *RentalRepo) Overlaps(ctx context.Context, carID string, start, end time.Time) (bool, error) {
	var n int
	err := r.DB.GetContext(ctx, &n, `SELECT COUNT(1)
		FROM rentals
		WHERE car_id=?
		  AND status IN ('pending','active')
		  AND NOT (? < start_date OR ? > end_date)`, carID, end, start)
	return n > 0, err
}
