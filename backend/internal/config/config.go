package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// я захардкодил секреты, тк мне не хочется в temp проекте что-то придумывать,
// все равно показывать на локале, проект скорее с ogen поиграться :)
const (
	defaultHTTPAddr         = ":8080"
	defaultDatabaseURL      = "postgres://ifbest:ifbest@postgres:5432/ifbest_analytics?sslmode=disable"
	defaultOpenAPISpecPath  = "openapi/openapi.yaml"
	defaultReadinessTimeout = 2 * time.Second
	defaultShutdownTimeout  = 10 * time.Second
)

type Config struct {
	HTTPAddr         string
	DatabaseURL      string
	OpenAPISpecPath  string
	ReadinessTimeout time.Duration
	ShutdownTimeout  time.Duration
}

func Load() (Config, error) {
	readinessTimeout, err := durationFromEnv("READINESS_TIMEOUT", defaultReadinessTimeout)
	if err != nil {
		return Config{}, err
	}

	shutdownTimeout, err := durationFromEnv("SHUTDOWN_TIMEOUT", defaultShutdownTimeout)
	if err != nil {
		return Config{}, err
	}

	return Config{
		HTTPAddr:         stringFromEnv("HTTP_ADDR", defaultHTTPAddr),
		DatabaseURL:      stringFromEnv("DATABASE_URL", defaultDatabaseURL),
		OpenAPISpecPath:  stringFromEnv("OPENAPI_SPEC_PATH", defaultOpenAPISpecPath),
		ReadinessTimeout: readinessTimeout,
		ShutdownTimeout:  shutdownTimeout,
	}, nil
}

func DatabaseURL() (string, error) {
	value := os.Getenv("DATABASE_URL")
	if value == "" {
		return "", errors.New("DATABASE_URL is required")
	}
	return value, nil
}

func stringFromEnv(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}

func durationFromEnv(name string, fallback time.Duration) (time.Duration, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}
	return parsed, nil
}
