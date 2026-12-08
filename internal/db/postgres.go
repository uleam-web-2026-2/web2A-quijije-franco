package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
)

//go:embed migrations/*.sql
var schema embed.FS

func OpenAndMigrate(ctx context.Context, url string) (*sql.DB, error) {
	if url == "" {
		return nil, fmt.Errorf("DATABASE_URL no configurada")
	}

	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		return nil, err
	}

	db := sql.OpenDB(stdlib.GetConnector(*cfg))

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}

	if os.Getenv("DB_MIGRAR") == "false" {
		return db, nil
	}

	migraciones := []string{
		"migrations/001_init.sql",
		"migrations/002_pagos.sql",
		"migrations/003_conversion.sql",
		"migrations/004_pagos_manuales.sql",
		"migrations/005_deuna.sql",
	}

	for _, archivo := range migraciones {
		b, err := schema.ReadFile(archivo)
		if err != nil {
			db.Close()
			return nil, err
		}

		if _, err := db.ExecContext(ctx, string(b)); err != nil {
			db.Close()
			return nil, fmt.Errorf(
				"error en migracion %s: %w",
				archivo,
				err,
			)
		}
	}

	return db, nil
}
