package repositories

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/your-username/car-rental/internal/models"
)

type PaymentRepo struct{ DB *sqlx.DB }

func NewPaymentRepo(db *sqlx.DB) *PaymentRepo { return &PaymentRepo{DB: db} }

func (r *PaymentRepo) Create(ctx context.Context, m *models.Payment) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO payments (id, rental_id, amount, method, status, paid_at) 
	VALUES (UUID(), ?, ?, ?, ?, ?)`,
		m.RentalID, m.Amount, m.Method, m.Status, m.PaidAt)
	return err
}

func (r *PaymentRepo) Get(ctx context.Context, id string) (*models.Payment, error) {
	var p models.Payment
	if err := r.DB.GetContext(ctx, &p, `SELECT * FROM payments WHERE id=?`, id); err != nil {
		return nil, err
	}
	return &p, nil
}

func (r *PaymentRepo) SumCompletedBetween(ctx context.Context, from, to time.Time) (float64, error) {
	var total float64
	err := r.DB.GetContext(ctx, &total, `SELECT COALESCE(SUM(amount),0) FROM payments WHERE status='completed' AND paid_at BETWEEN ? AND ?`, from, to)
	return total, err
}
