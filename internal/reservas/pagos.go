package reservas

import "time"

const (
	PagoPendiente = "pendiente"
	PagoAprobado  = "aprobado"
	PagoRechazado = "rechazado"
)

const (
	PagoVencido    = "vencido"
	PagoAnulado    = "anulado"
	MetodoTarjeta  = "tarjeta"
	MetodoEfectivo = "efectivo"
	MetodoDeUna    = "deuna"
)

type SolicitudPago struct {
	Referencia    string     `json:"referencia,omitempty"`
	Comprobante   string     `json:"comprobante,omitempty"`
	Metodo        string     `json:"metodo"`
	VenceEn       *time.Time `json:"vence_en,omitempty"`
	Clave         string     `json:"clave"`
	ReservaID     uint       `json:"reserva_id"`
	Monto         int64      `json:"monto"`
	Cupon         string     `json:"cupon"`
	MontoCobrado  int64      `json:"monto_cobrado"`
	Estado        string     `json:"estado"`
	Motivo        string     `json:"motivo"`
	CreadoEn      time.Time  `json:"creado_en"`
	ActualizadoEn time.Time  `json:"actualizado_en"`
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
