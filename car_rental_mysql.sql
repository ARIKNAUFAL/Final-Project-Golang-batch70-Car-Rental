-- car_rental_mysql.sql
-- MySQL 8.0+ SQL dump for Car Rental bootcamp project.

CREATE DATABASE IF NOT EXISTS car_rental CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
USE car_rental;

CREATE TABLE IF NOT EXISTS users (
  id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
  name VARCHAR(150) NOT NULL,
  email VARCHAR(255) NOT NULL UNIQUE,
  password_hash VARCHAR(255) NOT NULL,
  role ENUM('user','admin') NOT NULL DEFAULT 'user',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS car_categories (
  id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
  name VARCHAR(100) NOT NULL UNIQUE,
  description TEXT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS cars (
  id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
  category_id CHAR(36) NOT NULL,
  license_plate VARCHAR(50) NOT NULL UNIQUE,
  brand VARCHAR(100) NOT NULL,
  model VARCHAR(100) NULL,
  year SMALLINT NULL,
  price_per_day DECIMAL(12,2) NOT NULL DEFAULT 0.00,
  status ENUM('available','rented','maintenance') NOT NULL DEFAULT 'available',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT fk_cars_category FOREIGN KEY (category_id) REFERENCES car_categories(id) ON DELETE RESTRICT
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS rentals (
  id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
  user_id CHAR(36) NOT NULL,
  car_id CHAR(36) NOT NULL,
  start_date DATE NOT NULL,
  end_date DATE NOT NULL,
  total_price DECIMAL(14,2) NOT NULL,
  status ENUM('pending','active','completed','cancelled') NOT NULL DEFAULT 'pending',
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT chk_end_after_start CHECK (end_date >= start_date),
  CONSTRAINT fk_rentals_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
  CONSTRAINT fk_rentals_car FOREIGN KEY (car_id) REFERENCES cars(id) ON DELETE RESTRICT
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS payments (
  id CHAR(36) PRIMARY KEY DEFAULT (UUID()),
  rental_id CHAR(36) NOT NULL,
  amount DECIMAL(14,2) NOT NULL,
  method ENUM('card','bank_transfer','cash') NOT NULL,
  status ENUM('pending','completed','failed') NOT NULL DEFAULT 'pending',
  paid_at DATETIME NULL,
  created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
  CONSTRAINT fk_payments_rental FOREIGN KEY (rental_id) REFERENCES rentals(id) ON DELETE CASCADE
) ENGINE=InnoDB;

CREATE INDEX idx_cars_status ON cars(status);
CREATE INDEX idx_rentals_user ON rentals(user_id);
CREATE INDEX idx_rentals_car ON rentals(car_id);
CREATE INDEX idx_payments_rental ON payments(rental_id);

INSERT INTO users (id, name, email, password_hash, role) VALUES
  (UUID(), 'Admin', 'admin@example.com', '$2a$10$KIX5BqTn6b0d0B2p2ZbQpO6XyQjzFq1B6G7Y2mQ8qfL3dU5nZ3bFe', 'admin')
ON DUPLICATE KEY UPDATE email=email;

INSERT INTO users (id, name, email, password_hash, role) VALUES
  (UUID(), 'John Doe', 'user@example.com', '$2a$10$KIX5BqTn6b0d0B2p2ZbQpO6XyQjzFq1B6G7Y2mQ8qfL3dU5nZ3bFe', 'user')
ON DUPLICATE KEY UPDATE email=email;

INSERT INTO car_categories (id, name, description) VALUES
  (UUID(), 'Economy', 'Fuel efficient small cars - city friendly'),
  (UUID(), 'SUV', 'Spacious SUVs for family or offroad'),
  (UUID(), 'Luxury', 'Premium vehicles for comfort')
ON DUPLICATE KEY UPDATE name=name;

INSERT INTO cars (id, category_id, license_plate, brand, model, year, price_per_day, status) VALUES
  (UUID(), (SELECT id FROM car_categories WHERE name='Economy' LIMIT 1), 'B 1234 ABC', 'Toyota', 'Agya', 2019, 200000.00, 'available'),
  (UUID(), (SELECT id FROM car_categories WHERE name='SUV' LIMIT 1), 'B 5678 XYZ', 'Toyota', 'Fortuner', 2021, 750000.00, 'available'),
  (UUID(), (SELECT id FROM car_categories WHERE name='Luxury' LIMIT 1), 'B 9999 LUX', 'Mercedes', 'C200', 2022, 2000000.00, 'maintenance')
ON DUPLICATE KEY UPDATE license_plate=license_plate;

INSERT INTO rentals (id, user_id, car_id, start_date, end_date, total_price, status) VALUES
  (UUID(),
   (SELECT id FROM users WHERE email='user@example.com' LIMIT 1),
   (SELECT id FROM cars WHERE license_plate='B 1234 ABC' LIMIT 1),
   CURRENT_DATE, DATE_ADD(CURRENT_DATE, INTERVAL 3 DAY),
   (SELECT price_per_day FROM cars WHERE license_plate='B 1234 ABC') * 3,
   'active'
  );

INSERT INTO payments (id, rental_id, amount, method, status, paid_at) VALUES
  (UUID(),
   (SELECT id FROM rentals ORDER BY created_at DESC LIMIT 1),
   (SELECT total_price FROM rentals ORDER BY created_at DESC LIMIT 1),
   'bank_transfer',
   'completed',
   NOW()
  );
