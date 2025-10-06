package config

import (
	"os"
	"strconv"
)

type Config struct {
	AppPort           string
	DBHost            string
	DBPort            string
	DBUser            string
	DBPassword        string
	DBName            string
	JWTSecret         string
	JWTExpireMinutes  int
	BasicAuthUser     string
	BasicAuthPassword string
}

func Load() *Config {
	expireMinutes := 60
	if v := os.Getenv("JWT_EXPIRE_MINUTES"); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			expireMinutes = i
		}
	}

	return &Config{
		AppPort:           getenv("APP_PORT", "8080"),
		DBHost:            getenv("DB_HOST", "127.0.0.1"),
		DBPort:            getenv("DB_PORT", "3306"),
		DBUser:            getenv("DB_USER", "root"),
		DBPassword:        getenv("DB_PASSWORD", ""), // tanpa password
		DBName:            getenv("DB_NAME", "car_rental"),
		JWTSecret:         getenv("JWT_SECRET", "devjwtsecret"),
		JWTExpireMinutes:  expireMinutes,
		BasicAuthUser:     getenv("BASIC_AUTH_USERNAME", "admin_basic"),
		BasicAuthPassword: getenv("BASIC_AUTH_PASSWORD", "admin123"),
	}
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
