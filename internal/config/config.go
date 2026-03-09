package config

import (
	"os"

	"go-auth-service/internal/logger"

	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

type Config struct {
	AppPort    string
	DBUser     string
	DBPassword string
	DBHost     string
	DBPort     string
	DBName     string
	JWTSecret  string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		err = godotenv.Load("../.env")
		if err != nil {
			// Logger might not be initialized yet at this point,
			// but if it is, use it. Otherwise fall back to panic.
			if logger.Log != nil {
				logger.Log.Fatal("Error loading .env file", zap.Error(err))
			} else {
				panic("Error loading .env file: " + err.Error())
			}
		}
	}

	cfg := &Config{
		AppPort:    getEnv("APP_PORT", "8080"),
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBName:     getEnv("DB_NAME", "go_auth"),
		JWTSecret:  getEnv("JWT_SECRET", "supersecretkey"),
	}

	return cfg
}

func getEnv(key, defaultValue string) string {
	value := ""
	if value = os.Getenv(key); value == "" {
		value = defaultValue
	}
	return value
}
