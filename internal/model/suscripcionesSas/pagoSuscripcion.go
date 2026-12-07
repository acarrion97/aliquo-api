package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// PagoSuscripcion: registro de pagos por facturas del servicio SaaS
// (Documento Maestro v2.3, seccion 10.2).
type PagoSuscripcion struct {
	PagoSuscripcionId int `json:"pago_suscripcion_id"`
	basemodel.Base
	Monto                float64    `json:"monto"`
	Referencia           *string    `json:"referencia"`
	ClaveIdempotencia    string     `json:"clave_idempotencia"`
	ConfirmadoPor        *int       `json:"confirmado_por"`
	FechaPago            *time.Time `json:"fecha_pago"`
	FechaConfirmacion    *time.Time `json:"fecha_confirmacion"`
	FacturaSuscripcionId int        `json:"factura_suscripcion_id"`
}
