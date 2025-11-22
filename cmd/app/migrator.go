package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
)

func applyMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	path := "migrations/20250101_init.sql"

	pwd, _ := os.Getwd()
	log.Printf("Current working directory: %s", pwd)

	content, err := os.ReadFile(path)
	if err != nil {
		path = "../../migrations/20250101_init.sql"
		content, err = os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read migration file: %w", err)
		}
	}

	log.Println("Applying migrations...")

	_, err = pool.Exec(ctx, string(content))
	if err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	log.Println("Migrations applied successfully!")
	return nil
}
