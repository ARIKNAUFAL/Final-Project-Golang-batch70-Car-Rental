package repositories

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/your-username/car-rental/internal/models"
)

type CarsRepo struct{ DB *sqlx.DB }

func NewCarsRepo(db *sqlx.DB) *CarsRepo { return &CarsRepo{DB: db} }

func (r *CarsRepo) Create(ctx context.Context, m *models.Car) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO cars (id, category_id, license_plate, brand, model, year, price_per_day, status)
	VALUES (UUID(), ?, ?, ?, ?, ?, ?, 'available')`,
		m.CategoryID, m.LicensePlate, m.Brand, m.Model, m.Year, m.PricePerDay)
	return err
}

func (r *CarsRepo) Update(ctx context.Context, id string, m *models.Car) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE cars SET category_id=?, license_plate=?, brand=?, model=?, year=?, price_per_day=?, status=?, updated_at=NOW() WHERE id=?`,
		m.CategoryID, m.LicensePlate, m.Brand, m.Model, m.Year, m.PricePerDay, m.Status, id)
	return err
}

func (r *CarsRepo) Delete(ctx context.Context, id string) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM cars WHERE id=?`, id)
	return err
}

func (r *CarsRepo) Get(ctx context.Context, id string) (*models.Car, error) {
	var c models.Car
	if err := r.DB.GetContext(ctx, &c, `SELECT * FROM cars WHERE id=?`, id); err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CarsRepo) List(ctx context.Context, status, categoryID *string) ([]models.Car, error) {
	q := `SELECT * FROM cars`
	var args []interface{}
	if status != nil && categoryID != nil {
		q += ` WHERE status=? AND category_id=?`
		args = append(args, *status, *categoryID)
	} else if status != nil {
		q += ` WHERE status=?`
		args = append(args, *status)
	} else if categoryID != nil {
		q += ` WHERE category_id=?`
		args = append(args, *categoryID)
	}
	q += ` ORDER BY created_at DESC`
	var items []models.Car
	err := r.DB.SelectContext(ctx, &items, q, args...)
	return items, err
}

func (r *CarsRepo) MarkStatus(ctx context.Context, id string, status string) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE cars SET status=?, updated_at=NOW() WHERE id=?`, status, id)
	return err
}
