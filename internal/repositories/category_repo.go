package repositories

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/your-username/car-rental/internal/models"
)

type CategoryRepo struct{ DB *sqlx.DB }

func NewCategoryRepo(db *sqlx.DB) *CategoryRepo { return &CategoryRepo{DB: db} }

func (r *CategoryRepo) Create(ctx context.Context, m *models.CarCategory) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO car_categories (id, name, description) VALUES (UUID(), ?, ?)`, m.Name, m.Description)
	return err
}

func (r *CategoryRepo) Get(ctx context.Context, id string) (*models.CarCategory, error) {
	var c models.CarCategory
	err := r.DB.GetContext(ctx, &c, `SELECT * FROM car_categories WHERE id=?`, id)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *CategoryRepo) List(ctx context.Context) ([]models.CarCategory, error) {
	var items []models.CarCategory
	err := r.DB.SelectContext(ctx, &items, `SELECT * FROM car_categories ORDER BY created_at DESC`)
	return items, err
}

func (r *CategoryRepo) Update(ctx context.Context, id string, m *models.CarCategory) error {
	_, err := r.DB.ExecContext(ctx, `UPDATE car_categories SET name=?, description=?, updated_at=NOW() WHERE id=?`, m.Name, m.Description, id)
	return err
}

func (r *CategoryRepo) Delete(ctx context.Context, id string) error {
	_, err := r.DB.ExecContext(ctx, `DELETE FROM car_categories WHERE id=?`, id)
	return err
}
