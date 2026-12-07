package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/suscripcionesSas"
)

type FacturaSuscripcionResource struct {
	ID                int       `json:"factura_suscripcion_id"`
	SuscripcionId     int       `json:"suscripcion_id"`
	Periodo           time.Time `json:"periodo"`
	Monto             float64   `json:"monto"`
	FechaVencimiento  time.Time `json:"fecha_vencimiento"`
	Estado            string    `json:"estado"`
	ClaveIdempotencia string    `json:"clave_idempotencia"`
}

func NewFacturaSuscripcionResource(factura model.FacturaSuscripcion) FacturaSuscripcionResource {
	return FacturaSuscripcionResource{
		ID:                factura.FacturaSuscripcionId,
		SuscripcionId:     factura.SuscripcionId,
		Periodo:           factura.Periodo,
		Monto:             factura.Monto,
		FechaVencimiento:  factura.FechaVencimiento,
		Estado:            factura.Estado,
		ClaveIdempotencia: factura.ClaveIdempotencia,
	}
}
