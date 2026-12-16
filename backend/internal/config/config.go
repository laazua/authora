package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds application runtime configuration.
type Config struct {
	Env       string
	Port      string
	DB        DBConfig
	Redis     RedisConfig
	RateLimit RateLimitConfig
}

type RateLimitConfig struct {
	LoginPerMin      int
	RefreshPerMin    int
	IntrospectPerMin int
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

func (d DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		d.Host, d.Port, d.User, d.Password, d.Name, d.SSLMode,
	)
}

// Load reads configuration from environment variables and validates required values.
func Load() (Config, error) {
	cfg := Config{
		Env:  getEnv("APP_ENV", "development"),
		Port: getEnv("APP_PORT", "8080"),
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "authora"),
			Password: os.Getenv("DB_PASSWORD"),
			Name:     getEnv("DB_NAME", "authora"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: os.Getenv("REDIS_PASSWORD"),
			DB:       0,
		},
		RateLimit: RateLimitConfig{
			LoginPerMin:      getEnvInt("RATE_LIMIT_LOGIN_PER_MIN", 10),
			RefreshPerMin:    getEnvInt("RATE_LIMIT_REFRESH_PER_MIN", 30),
			IntrospectPerMin: getEnvInt("RATE_LIMIT_INTROSPECT_PER_MIN", 60),
		},
	}

	if cfg.DB.Password == "" {
		return Config{}, fmt.Errorf("missing required config: DB_PASSWORD")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}
