package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	ServerPort string
	DB         DBConfig
	Cache      CacheConfig
}

type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func (c DBConfig) DSN() string {
	return "host=" + c.Host +
		" user=" + c.User +
		" password=" + c.Password +
		" dbname=" + c.DBName +
		" port=" + c.Port +
		" sslmode=" + c.SSLMode
}

type CacheConfig struct {
	TTL             time.Duration
	CleanupInterval time.Duration
	MaxEntrySize    int
}

func Load() *Config {
	return &Config{
		ServerPort: envOrDefault("SERVER_PORT", "8080"),
		DB: DBConfig{
			Host:     envOrDefault("DB_HOST", "localhost"),
			Port:     envOrDefault("DB_PORT", "5432"),
			User:     envOrDefault("DB_USER", "postgres"),
			Password: envOrDefault("DB_PASSWORD", "postgres"),
			DBName:   envOrDefault("DB_NAME", "lss"),
			SSLMode:  envOrDefault("DB_SSLMODE", "disable"),
		},
		Cache: CacheConfig{
			TTL:             envOrDuration("CACHE_TTL", 10*time.Minute),
			CleanupInterval: envOrDuration("CACHE_CLEANUP_INTERVAL", 5*time.Minute),
			MaxEntrySize:    envOrInt("CACHE_MAX_ENTRY_SIZE", 500),
		},
	}
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envOrDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		d, err := time.ParseDuration(v)
		if err == nil {
			return d
		}
	}
	return fallback
}

func envOrInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		n, err := strconv.Atoi(v)
		if err == nil {
			return n
		}
	}
	return fallback
}
