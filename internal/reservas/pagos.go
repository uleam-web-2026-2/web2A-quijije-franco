package reservas

import "time"

const (
	PagoPendiente = "pendiente"
	PagoAprobado  = "aprobado"
	PagoRechazado = "rechazado"
)

type SolicitudPago struct {
	Clave         string    `json:"clave"`
	ReservaID     uint      `json:"reserva_id"`
	Monto         int64     `json:"monto"`
	Cupon         string    `json:"cupon"`
	MontoCobrado  int64     `json:"monto_cobrado"`
	Estado        string    `json:"estado"`
	Motivo        string    `json:"motivo"`
	CreadoEn      time.Time `json:"creado_en"`
	ActualizadoEn time.Time `json:"actualizado_en"`
}

type PedidoCobro struct {
	Clave     string `json:"clave"`
	ReservaID uint   `json:"reserva_id"`
	Monto     int64  `json:"monto"`
	Cupon     string `json:"cupon"`
	Tarjeta   string `json:"tarjeta"`
}

type CobroResuelto struct {
	Clave        string `json:"clave"`
	ReservaID    uint   `json:"reserva_id"`
	Estado       string `json:"estado"`
	MontoCobrado int64  `json:"monto_cobrado"`
	Motivo       string `json:"motivo"`
}
