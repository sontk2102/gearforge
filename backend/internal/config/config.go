package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DatabaseURL   string
	Port          string
	JWTSecret     string
	SeedDemo      bool
	MigrationsDir string
	CORSOrigins   []string
}

func Load() Config {
	port := env("PORT", "8080")
	seed := true
	if v := os.Getenv("SEED_DEMO"); v != "" {
		seed, _ = strconv.ParseBool(v)
	}
	origins := []string{"http://localhost:5173", "http://127.0.0.1:5173"}
	if v := os.Getenv("CORS_ORIGINS"); v != "" {
		origins = nil
		for _, o := range strings.Split(v, ",") {
			if o = strings.TrimSpace(o); o != "" {
				origins = append(origins, o)
			}
		}
	}
	return Config{
		DatabaseURL:   env("DATABASE_URL", "postgres://gearforge:gearforge@localhost:5432/gearforge?sslmode=disable"),
		Port:          port,
		JWTSecret:     env("JWT_SECRET", "gearforge-dev-secret-change-me"),
		SeedDemo:      seed,
		MigrationsDir: os.Getenv("MIGRATIONS_DIR"),
		CORSOrigins:   origins,
	}
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
