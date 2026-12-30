package config

import "os"

// Config holds process configuration, parsed from the environment once at
// startup. It carries no behaviour and imports nothing internal.
type Config struct {
	Addr        string // listen address, e.g. ":8080"
	DatabaseURL string // Postgres DSN
}

// Load reads configuration from the environment, applying sensible dev defaults.
func Load() Config {
	return Config{
		Addr:        env("ADDR", ":8080"),
		DatabaseURL: env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/tbs?sslmode=disable"),
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
