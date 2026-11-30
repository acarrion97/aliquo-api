package config

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"strconv"
)

// Config holds the runtime configuration read from environment variables.
type Config struct {
	AppEnv      string
	HTTPPort    string
	Debug       bool
	DatabaseURL string
}

// Load reads and validates the configuration from the environment.
func Load() (Config, error) {
	cfg := Config{
		AppEnv:      getEnv("APP_ENV", "development"),
		HTTPPort:    getEnv("HTTP_PORT", "8080"),
		DatabaseURL: databaseURL(),
	}

	debug, err := getBool("DEBUG", false)
	if err != nil {
		return Config{}, err
	}
	cfg.Debug = debug

	port, err := strconv.Atoi(cfg.HTTPPort)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, fmt.Errorf("HTTP_PORT must be a valid port number, got %q", cfg.HTTPPort)
	}

	return cfg, nil
}

// databaseURL returns DATABASE_URL when set; otherwise it builds a connection
// URL from the POSTGRES_* variables (PostgreSQL on localhost by default).
func databaseURL() string {
	if value := os.Getenv("DATABASE_URL"); value != "" {
		return value
	}

	host := getEnv("POSTGRES_HOST", "127.0.0.1")
	port := getEnv("PGPORT", "5432")
	user := getEnv("POSTGRES_USER", "postgres")
	database := getEnv("POSTGRES_DB", "postgres")

	u := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(user, os.Getenv("POSTGRES_PASSWORD")),
		Host:   net.JoinHostPort(host, port),
		Path:   database,
	}
	query := u.Query()
	query.Set("sslmode", "disable")
	u.RawQuery = query.Encode()
	return u.String()
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func getBool(key string, fallback bool) (bool, error) {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a boolean, got %q", key, value)
	}
	return parsed, nil
}
