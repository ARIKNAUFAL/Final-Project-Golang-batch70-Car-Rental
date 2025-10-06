package models

import "time"

type User struct {
	ID           string    `db:"id" json:"id"`
	Name         string    `db:"name" json:"name"`
	Email        string    `db:"email" json:"email"`
	PasswordHash string    `db:"password_hash" json:"-"`
	Role         string    `db:"role" json:"role"`
	CreatedAt    time.Time `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at" json:"updated_at"`
}

type CarCategory struct {
	ID          string     `db:"id" json:"id"`
	Name        string     `db:"name" json:"name"`
	Description *string    `db:"description" json:"description,omitempty"`
	CreatedAt   time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at" json:"updated_at"`
}

type Car struct {
	ID           string     `db:"id" json:"id"`
	CategoryID   string     `db:"category_id" json:"category_id"`
	LicensePlate string     `db:"license_plate" json:"license_plate"`
	Brand        string     `db:"brand" json:"brand"`
	Model        *string    `db:"model" json:"model,omitempty"`
	Year         *int       `db:"year" json:"year,omitempty"`
	PricePerDay  float64    `db:"price_per_day" json:"price_per_day"`
	Status       string     `db:"status" json:"status"`
	CreatedAt    time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at" json:"updated_at"`
}

type Rental struct {
	ID         string    `db:"id" json:"id"`
	UserID     string    `db:"user_id" json:"user_id"`
	CarID      string    `db:"car_id" json:"car_id"`
	StartDate  time.Time `db:"start_date" json:"start_date"`
	EndDate    time.Time `db:"end_date" json:"end_date"`
	TotalPrice float64   `db:"total_price" json:"total_price"`
	Status     string    `db:"status" json:"status"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}

type Payment struct {
	ID        string     `db:"id" json:"id"`
	RentalID  string     `db:"rental_id" json:"rental_id"`
	Amount    float64    `db:"amount" json:"amount"`
	Method    string     `db:"method" json:"method"`
	Status    string     `db:"status" json:"status"`
	PaidAt    *time.Time `db:"paid_at" json:"paid_at,omitempty"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt time.Time  `db:"updated_at" json:"updated_at"`
}
