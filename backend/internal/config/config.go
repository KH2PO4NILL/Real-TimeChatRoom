package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config contains runtime settings loaded from environment variables.
type Config struct {
	AppEnv            string
	HTTPAddr          string
	MySQLDSN          string
	RedisAddr         string
	RedisPassword     string
	RedisDB           int
	JWTSecret         string
	JWTExpiresIn      time.Duration
	WSReadBufferSize  int
	WSWriteBufferSize int
	WSAllowedOrigins  []string
}

// Load reads configuration from .env and the process environment.
func Load() (*Config, error) {
	_ = godotenv.Load()

	redisDB, err := strconv.Atoi(getEnv("REDIS_DB", "0"))
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_DB: %w", err)
	}

	jwtExpiresIn, err := time.ParseDuration(getEnv("JWT_EXPIRES_IN", "24h"))
	if err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRES_IN: %w", err)
	}

	readBufferSize, err := strconv.Atoi(getEnv("WS_READ_BUFFER_SIZE", "1024"))
	if err != nil {
		return nil, fmt.Errorf("invalid WS_READ_BUFFER_SIZE: %w", err)
	}

	writeBufferSize, err := strconv.Atoi(getEnv("WS_WRITE_BUFFER_SIZE", "1024"))
	if err != nil {
		return nil, fmt.Errorf("invalid WS_WRITE_BUFFER_SIZE: %w", err)
	}

	cfg := &Config{
		AppEnv:            getEnv("APP_ENV", "development"),
		HTTPAddr:          getEnv("HTTP_ADDR", ":8080"),
		MySQLDSN:          os.Getenv("MYSQL_DSN"),
		RedisAddr:         getEnv("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:     os.Getenv("REDIS_PASSWORD"),
		RedisDB:           redisDB,
		JWTSecret:         os.Getenv("JWT_SECRET"),
		JWTExpiresIn:      jwtExpiresIn,
		WSReadBufferSize:  readBufferSize,
		WSWriteBufferSize: writeBufferSize,
		WSAllowedOrigins:  splitCSV(os.Getenv("WS_ALLOWED_ORIGINS")),
	}

	if cfg.MySQLDSN == "" {
		return nil, fmt.Errorf("MYSQL_DSN is required")
	}
	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET is required")
	}

	return cfg, nil
}

func splitCSV(value string) []string {
	values := make([]string, 0)
	for _, item := range strings.Split(value, ",") {
		if item = strings.TrimSpace(item); item != "" {
			values = append(values, item)
		}
	}
	return values
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
