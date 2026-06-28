package config

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	Addr       string
	DBPath     string
	CORSOrigin string
}

func Load() Config {
	cfg := Config{
		Addr:       envString("TODO_ADDR", ":8080"),
		DBPath:     envString("TODO_DB_PATH", filepath.Join("data", "todos.db")),
		CORSOrigin: envString("TODO_CORS_ORIGIN", "http://localhost:3000"),
	}

	flag.StringVar(&cfg.Addr, "addr", cfg.Addr, "HTTP listen address")
	flag.StringVar(&cfg.DBPath, "db", cfg.DBPath, "SQLite database path")
	flag.Parse()

	return cfg
}

func envString(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}
