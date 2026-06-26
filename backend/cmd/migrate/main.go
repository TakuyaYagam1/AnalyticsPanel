package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ifbest/analytics-panel/backend/internal/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const (
	defaultMigrationsDir = "db/migrations"
	defaultSeedDir       = "db/seed"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	databaseURL, err := config.DatabaseURL()
	if err != nil {
		logger.Error("load database url", "error", err)
		os.Exit(1)
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		logger.Error("open postgres", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		logger.Error("ping postgres", "error", err)
		os.Exit(1)
	}

	if err := goose.SetDialect("postgres"); err != nil {
		logger.Error("set goose dialect", "error", err)
		os.Exit(1)
	}

	migrationsDir := stringFromEnv("MIGRATIONS_DIR", defaultMigrationsDir)
	if err := goose.UpContext(ctx, db, migrationsDir); err != nil {
		logger.Error("run migrations", "error", err)
		os.Exit(1)
	}

	if stringFromEnv("RUN_SEED", "true") == "true" {
		seedDir := stringFromEnv("SEED_DIR", defaultSeedDir)
		if err := applySeedFiles(ctx, db, seedDir); err != nil {
			logger.Error("apply seed", "error", err)
			os.Exit(1)
		}
	}

	logger.Info("database is migrated")
}

func applySeedFiles(ctx context.Context, db *sql.DB, seedDir string) error {
	entries, err := os.ReadDir(seedDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("read seed dir: %w", err)
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		files = append(files, filepath.Join(seedDir, entry.Name()))
	}
	sort.Strings(files)

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin seed tx: %w", err)
	}
	defer tx.Rollback()

	for _, file := range files {
		sqlBytes, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read seed file %s: %w", file, err)
		}
		if _, err := tx.ExecContext(ctx, string(sqlBytes)); err != nil {
			return fmt.Errorf("execute seed file %s: %w", file, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit seed tx: %w", err)
	}

	return nil
}

func stringFromEnv(name, fallback string) string {
	value := os.Getenv(name)
	if value == "" {
		return fallback
	}
	return value
}
