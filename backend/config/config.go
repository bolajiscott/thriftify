package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	JWTConfig      JWTConfig
	PostgresConfig PostgresConfig
	AlatConfig     AlatConfig
	HTTPConfig     HTTPConfig
}

type JWTConfig struct {
	JWTSecret string
}
type HTTPConfig struct {
	Port int64
}
type PostgresConfig struct {
	User     string
	Password string
	Host     string
	Port     int64
	Database string
	MaxConn  int64
}

type AlatConfig struct {
}

func LoadConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		PostgresConfig: PostgresConfig{
			User:     getEnvStringOrDefault("POSTGRES_USER", "postgres"),
			Password: getEnvStringOrDefault("POSTGRES_PASSWORD", ""),
			Host:     getEnvStringOrDefault("POSTGRES_HOST", "localhost"),
			Port:     getEnvIntOrDefault("POSTGRES_PORT", 5432),
			Database: getEnvStringOrDefault("POSTGRES_DB", ""),
			MaxConn:  getEnvIntOrDefault("POSTGRES_MAXCONN", 10),
		},
		AlatConfig: AlatConfig{},
		HTTPConfig: HTTPConfig{
			Port: getEnvIntOrDefault("HTTP_PORT", 8080),
		},
		JWTConfig: JWTConfig{
			JWTSecret: getEnvStringOrDefault("JWT_SECRET", "secret"),
		},
	}

	return cfg, nil
}

func getEnvStringOrDefault(key, defaultValue string) string {
	if key == "" {
		return defaultValue
	}

	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}

	return val
}

func getEnvIntOrDefault(key string, defaultValue int64) int64 {
	if key == "" {
		return defaultValue
	}

	val := os.Getenv(key)
	if val == "" {
		return defaultValue
	}

	parsedVal, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return defaultValue
	}

	return parsedVal
}
