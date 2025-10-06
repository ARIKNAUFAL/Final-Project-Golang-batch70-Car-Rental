# Car Rental – Final Project (Golang, MySQL)

REST API backend untuk aplikasi Car Rental, sesuai brief bootcamp. **Stack:** Go 1.22, MySQL 8.0+, sqlx, JWT, bcrypt.  
**Auth:** Basic Auth (admin minimal 1–2 endpoint) + JWT (plus).  
**Role:** `user`, `admin`.

## Setup Cepat (MySQL)
```bash
# 1) Buat DB & import schema + seed
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS car_rental;"
mysql -u root -p car_rental < car_rental_mysql.sql

# 2) ENV
cp .env.example .env   # sesuaikan DB_USER/DB_PASSWORD/JWT_SECRET

# 3) Run
go mod tidy
go run ./cmd/server    # http://localhost:8080
```

## ERD (teks)
- users 1..* rentals
- car_categories 1..* cars
- cars 1..* rentals
- rentals 1..* payments

## Endpoint Utama
- `POST /api/users/register` (public)
- `POST /api/users/login` (public, JWT issuance)
- `GET /api/cars` (public), `GET /api/cars/{id}` (public), `GET /api/cars/available?start_date=&end_date=&category_id=` (public)
- `POST /api/cars` (JWT admin), `PUT /api/cars/{id}` (JWT admin), `DELETE /api/cars/{id}` (JWT admin)
- **Categories (Basic Auth)**: `POST/GET/GET{id}/PUT{id}/DELETE{id}`
- Rentals (JWT user): `POST /api/rentals`, `GET /api/rentals`, `GET /api/rentals/{id}`, `PUT /api/rentals/{id}/return`, `PUT /api/rentals/{id}/cancel`
- Payments: `POST /api/payments` (JWT user), `POST /api/payments/webhook-mock` (public)
- Admin report: `GET /api/admin/reports/revenue?from=&to=` (JWT admin)

## cURL Singkat
```bash
# register
curl -s -X POST http://localhost:8080/api/users/register -H "Content-Type: application/json"  -d '{"name":"John","email":"john@example.com","password":"pass1234"}'

# login
ACCESS=$(curl -s -X POST http://localhost:8080/api/users/login -H "Content-Type: application/json"  -d '{"email":"john@example.com","password":"pass1234"}' | jq -r '.data.access_token')

# basic auth categories
curl -u "admin_basic:admin_basic_password" http://localhost:8080/api/categories | jq
```

## Testing
```bash
go test ./...
```
