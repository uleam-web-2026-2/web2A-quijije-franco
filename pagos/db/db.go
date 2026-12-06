package db

import (
	"context"
	"database/sql"
	_ "embed"

	_ "github.com/jackc/pgx/v5/stdlib"
)

//go:embed 001_init.sql
var esquema string

func Abrir(ctx context.Context, url string) (*sql.DB, error) {
	conexion, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}

	if err := conexion.PingContext(ctx); err != nil {
		conexion.Close()
		return nil, err
	}

	return conexion, nil
}

func Migrar(ctx context.Context, conexion *sql.DB) error {
	_, err := conexion.ExecContext(ctx, esquema)
	return err
}
