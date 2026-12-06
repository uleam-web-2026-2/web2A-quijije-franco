package cola

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"time"
)

const (
	TemaCobroPedido   = "cobro_pedido"
	TemaCobroResuelto = "cobro_resuelto"
)

type Ejecutor interface {
	ExecContext(
		context.Context,
		string,
		...any,
	) (sql.Result, error)
}

type Atendedor func(context.Context, []byte) error

func Publicar(
	ctx context.Context,
	db Ejecutor,
	tema string,
	mensaje any,
) error {
	cuerpo, err := json.Marshal(mensaje)
	if err != nil {
		return err
	}

	_, err = db.ExecContext(
		ctx,
		`INSERT INTO cola.mensajes (tema, cuerpo)
		 VALUES ($1, $2::jsonb)`,
		tema,
		string(cuerpo),
	)

	return err
}

func ProcesarUno(
	ctx context.Context,
	db *sql.DB,
	tema string,
	atender Atendedor,
) (bool, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}

	defer tx.Rollback()

	var id int64
	var cuerpo []byte

	err = tx.QueryRowContext(
		ctx,
		`SELECT id, cuerpo
		 FROM cola.mensajes
		 WHERE tema = $1
		   AND procesado_en IS NULL
		 ORDER BY id
		 LIMIT 1
		 FOR UPDATE SKIP LOCKED`,
		tema,
	).Scan(&id, &cuerpo)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if err := atender(ctx, cuerpo); err != nil {
		return false, err
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE cola.mensajes
		 SET procesado_en = NOW()
		 WHERE id = $1`,
		id,
	)

	if err != nil {
		return false, err
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}

	return true, nil
}

func Escuchar(
	ctx context.Context,
	db *sql.DB,
	tema string,
	intervalo time.Duration,
	atender Atendedor,
) {
	ticker := time.NewTicker(intervalo)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			for {
				procesado, err := ProcesarUno(
					ctx,
					db,
					tema,
					atender,
				)

				if err != nil {
					slog.Error(
						"error procesando mensaje",
						"tema", tema,
						"error", err,
					)
					break
				}

				if !procesado {
					break
				}
			}
		}
	}
}
