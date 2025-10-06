package repositories

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/your-username/car-rental/internal/models"
)

type UserRepo struct {
	DB *sqlx.DB
}

func NewUserRepo(db *sqlx.DB) *UserRepo { return &UserRepo{DB: db} }

func (r *UserRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	var u models.User
	err := r.DB.GetContext(ctx, &u, `SELECT * FROM users WHERE email=?`, email)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) Create(ctx context.Context, u *models.User) error {
	_, err := r.DB.ExecContext(ctx, `INSERT INTO users (id, name, email, password_hash, role) VALUES (UUID(), ?, ?, ?, ?)`,
		u.Name, u.Email, u.PasswordHash, u.Role)
	return err
}
