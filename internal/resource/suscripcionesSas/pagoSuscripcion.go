package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/suscripcionesSas"
)

type PagoSuscripcionResource struct {
	ID                   int        `json:"pago_suscripcion_id"`
	FacturaSuscripcionId int        `json:"factura_suscripcion_id"`
	Monto                float64    `json:"monto"`
	Referencia           *string    `json:"referencia"`
	Estado               string     `json:"estado"`
	ClaveIdempotencia    string     `json:"clave_idempotencia"`
	FechaPago            *time.Time `json:"fecha_pago"`
	ConfirmadoPor        *int       `json:"confirmado_por"`
	FechaConfirmacion    *time.Time `json:"fecha_confirmacion"`
}

func NewPagoSuscripcionResource(pago model.PagoSuscripcion) PagoSuscripcionResource {
	return PagoSuscripcionResource{
		ID:                   pago.PagoSuscripcionId,
		FacturaSuscripcionId: pago.FacturaSuscripcionId,
		Monto:                pago.Monto,
		Referencia:           pago.Referencia,
		Estado:               pago.Estado,
		ClaveIdempotencia:    pago.ClaveIdempotencia,
		FechaPago:            pago.FechaPago,
		ConfirmadoPor:        pago.ConfirmadoPor,
		FechaConfirmacion:    pago.FechaConfirmacion,
	}
}
