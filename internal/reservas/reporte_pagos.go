package reservas

import "context"

func (r SQLRepositorio) ResumenPorMetodo(ctx context.Context) (map[string]int, error) {
	resultado := map[string]int{
		"tarjeta":  0,
		"efectivo": 0,
		"deuna":    0,
	}

	filas, err := r.DB.QueryContext(ctx, `
        SELECT metodo, COUNT(*)
        FROM solicitudes_pago
        WHERE estado = 'aprobado'
        GROUP BY metodo
    `)

	if err != nil {
		return nil, err
	}

	defer filas.Close()

	for filas.Next() {
		var metodo string
		var cantidad int

		if err := filas.Scan(&metodo, &cantidad); err != nil {
			return nil, err
		}

		resultado[metodo] = cantidad
	}

	return resultado, filas.Err()
}
