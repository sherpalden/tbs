package config

import (
	"os"
	"strconv"
)

// Config holds process configuration, parsed from the environment once at
// startup. It carries no behaviour and imports nothing internal.
type Config struct {
	Addr        string // listen address, e.g. ":8080"
	DatabaseURL string // Postgres DSN

	// PaymentDeclineOverCents, when > 0, makes the mock gateway decline charges
	// above this amount — a knob for demonstrating the decline path. 0 approves
	// everything.
	PaymentDeclineOverCents int64
}

// Load reads configuration from the environment, applying sensible dev defaults.
func Load() Config {
	return Config{
		Addr:                    env("ADDR", ":8080"),
		DatabaseURL:             env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/tbs?sslmode=disable"),
		PaymentDeclineOverCents: envInt("PAYMENT_DECLINE_OVER_CENTS", 0),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}
