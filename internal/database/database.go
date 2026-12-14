package database

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"time"

	"secure-task-management/ent"

	entsql "entgo.io/ent/dialect/sql"
	_ "github.com/lib/pq"
)

func Connect() (*ent.Client, error) {
	dbURL := os.Getenv("DATABASE_URL")

	if dbURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is not configured")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	driver := entsql.OpenDB("postgres", db)
	client := ent.NewClient(ent.Driver(driver))

	return client, nil
}
