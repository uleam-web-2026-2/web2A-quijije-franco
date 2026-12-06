package httpapi

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/uleam-web-2026-2/servA-quijije-franco/internal/auth"
)

type ReservaDirectaHandler struct {
	DB *sql.DB
}

func responderDirecta(w http.ResponseWriter, codigo int, datos any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(codigo)
	json.NewEncoder(w).Encode(datos)
}

func errorDirecta(w http.ResponseWriter, codigo int, mensaje string) {
	responderDirecta(w, codigo, map[string]any{
		"ok":    false,
		"error": mensaje,
	})
}

func (h ReservaDirectaHandler) Canchas(w http.ResponseWriter, r *http.Request) {
	filas, err := h.DB.QueryContext(r.Context(), `
        SELECT c.cancha_id, co.nombre, c.tipo,
               c.capacidad, c.precio_referencia
        FROM canchas c
        JOIN complejos co ON co.complejo_id=c.complejo_id
        ORDER BY c.cancha_id
    `)

	if err != nil {
		errorDirecta(w, 500, "No se pudieron consultar las canchas")
		return
	}
	defer filas.Close()

	lista := make([]map[string]any, 0)

	for filas.Next() {
		var id, capacidad int
		var nombre, tipo string
		var precio float64

		if err := filas.Scan(&id, &nombre, &tipo, &capacidad, &precio); err != nil {
			errorDirecta(w, 500, "Error al consultar cancha")
			return
		}

		lista = append(lista, map[string]any{
			"cancha_id": id,
			"nombre":    nombre,
			"tipo":      tipo,
			"capacidad": capacidad,
			"precio":    precio,
		})
	}

	if filas.Err() != nil {
		errorDirecta(w, 500, "Error al consultar canchas")
		return
	}

	responderDirecta(w, 200, map[string]any{
		"ok":    true,
		"datos": lista,
	})
}

func (h ReservaDirectaHandler) Crear(w http.ResponseWriter, r *http.Request) {
	claims := auth.ClaimsFrom(r)

	if claims == nil || claims.UsuarioID == 0 || claims.Rol != "cliente" {
		errorDirecta(w, 403, "Acceso no autorizado")
		return
	}

	var entrada struct {
		CanchaID int64     `json:"cancha_id"`
		Inicio   time.Time `json:"inicio"`
		Duracion int       `json:"duracion"`
		Personas int       `json:"personas"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	if json.NewDecoder(r.Body).Decode(&entrada) != nil {
		errorDirecta(w, 400, "Datos invalidos")
		return
	}

	if entrada.CanchaID <= 0 ||
		!entrada.Inicio.After(time.Now()) ||
		entrada.Duracion < 60 ||
		entrada.Duracion > 180 ||
		entrada.Duracion%60 != 0 ||
		entrada.Personas < 1 {
		errorDirecta(w, 422, "Revisa la fecha, duracion y participantes")
		return
	}

	ctx := r.Context()
	fin := entrada.Inicio.Add(time.Duration(entrada.Duracion) * time.Minute)

	tx, err := h.DB.BeginTx(ctx, nil)
	if err != nil {
		errorDirecta(w, 500, "No se pudo iniciar la reserva")
		return
	}
	defer tx.Rollback()

	var clienteID, complejoID int64
	var capacidad int
	var precio float64

	err = tx.QueryRowContext(ctx, `
        SELECT cliente_id FROM clientes WHERE usuario_id=$1
    `, claims.UsuarioID).Scan(&clienteID)

	if err != nil {
		errorDirecta(w, 403, "Perfil de cliente no disponible")
		return
	}

	_, err = tx.ExecContext(ctx,
		"SELECT pg_advisory_xact_lock($1)", entrada.CanchaID)

	if err != nil {
		errorDirecta(w, 500, "No se pudo verificar disponibilidad")
		return
	}

	err = tx.QueryRowContext(ctx, `
        SELECT complejo_id, capacidad, precio_referencia
        FROM canchas WHERE cancha_id=$1
    `, entrada.CanchaID).Scan(&complejoID, &capacidad, &precio)

	if err == sql.ErrNoRows {
		errorDirecta(w, 404, "Cancha inexistente")
		return
	}

	if err != nil {
		errorDirecta(w, 500, "Error al consultar cancha")
		return
	}

	if entrada.Personas > capacidad {
		errorDirecta(w, 422, "Se supera la capacidad de la cancha")
		return
	}

	var ocupado bool

	err = tx.QueryRowContext(ctx, `
        SELECT EXISTS(
            SELECT 1
            FROM reservas r
            JOIN ofertas o ON o.oferta_id=r.oferta_id
            WHERE o.cancha_id=$1
              AND r.estado IN ('pendiente','confirmada','pagada')
              AND r.inicio < $3
              AND r.fin > $2
        )
    `, entrada.CanchaID, entrada.Inicio, fin).Scan(&ocupado)

	if err != nil {
		errorDirecta(w, 500, "Error al verificar horario")
		return
	}

	if ocupado {
		errorDirecta(w, 409, "La cancha ya esta reservada en ese horario")
		return
	}

	monto := precio * float64(entrada.Duracion/60)

	var solicitudID, ofertaID, reservaID int64

	err = tx.QueryRowContext(ctx, `
        INSERT INTO solicitudes(
            cliente_id, fecha_evento, duracion_minutos,
            cantidad_personas, presupuesto_maximo, estado
        )
        VALUES($1,$2,$3,$4,$5,'adjudicada')
        RETURNING solicitud_id
    `, clienteID, entrada.Inicio, entrada.Duracion,
		entrada.Personas, monto).Scan(&solicitudID)

	if err != nil {
		errorDirecta(w, 500, "No se pudo crear la solicitud")
		return
	}

	err = tx.QueryRowContext(ctx, `
        INSERT INTO ofertas(
            solicitud_id, complejo_id, cancha_id,
            monto_total, detalle, vence_en, estado
        )
        VALUES($1,$2,$3,$4,'Reserva directa',$5,'aceptada')
        RETURNING oferta_id
    `, solicitudID, complejoID, entrada.CanchaID,
		monto, entrada.Inicio).Scan(&ofertaID)

	if err != nil {
		errorDirecta(w, 500, "No se pudo crear la oferta")
		return
	}

	err = tx.QueryRowContext(ctx, `
        INSERT INTO reservas(
            oferta_id, inicio, fin, monto_acordado,
            comision_app, monto_proveedor, estado
        )
        VALUES($1,$2,$3,$4,ROUND($4::numeric*0.10,2),
               $4::numeric-ROUND($4::numeric*0.10,2),'pendiente')
        RETURNING reserva_id
    `, ofertaID, entrada.Inicio, fin, monto).Scan(&reservaID)

	if err != nil {
		errorDirecta(w, 500, "No se pudo guardar la reserva")
		return
	}

	_, err = tx.ExecContext(ctx, `
        INSERT INTO pagos(
            oferta_id, monto, url_comprobante, estado, fecha_pago
        )
        VALUES($1,$2,'','pendiente',NOW())
    `, ofertaID, monto)

	if err != nil {
		errorDirecta(w, 500, "No se pudo preparar el pago")
		return
	}

	if tx.Commit() != nil {
		errorDirecta(w, 500, "No se pudo confirmar la operacion")
		return
	}

	responderDirecta(w, 201, map[string]any{
		"ok": true,
		"datos": map[string]any{
			"reserva_id":     reservaID,
			"estado":         "pendiente",
			"monto_acordado": monto,
		},
	})
}
