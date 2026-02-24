package config

import (
	"fmt"
	"os"
)

type Config struct {
	HTTPAddr    string
	PostgresDSN string
}

func FromEnv() Config {
	addr := getenv("HTTP_ADDR", ":8080")
	dsn := getenv("POSTGRES_DSN", "")
	if dsn == "" {
		dsn = fmt.Sprintf(
			"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
			getenv("POSTGRES_HOST", "db"),
			getenv("POSTGRES_PORT", "5432"),
			getenv("POSTGRES_USER", "postgres"),
			getenv("POSTGRES_PASSWORD", "postgres"),
			getenv("POSTGRES_DB", "orgdb"),
		)
	}
	return Config{HTTPAddr: addr, PostgresDSN: dsn}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
