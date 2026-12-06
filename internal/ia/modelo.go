package ia

import "context"

type Modelo interface {
	Generar(ctx context.Context, mensaje string) (string, error)
}

type Solicitud struct {
	Deporte       string  `json:"deporte"`
	Presupuesto   float64 `json:"presupuesto"`
	Participantes int     `json:"participantes"`
}

type Recomendacion struct {
	Proveedor     string `json:"proveedor"`
	Recomendacion string `json:"recomendacion"`
	Disponible    bool   `json:"disponible"`
}
