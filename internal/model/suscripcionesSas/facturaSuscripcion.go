package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// FacturaSuscripcion: obligacion de pago comercial a ALIQUO, separada de
// alicuotas (Documento Maestro v2.3, seccion 10.2).
type FacturaSuscripcion struct {
	FacturaSuscripcionId int `json:"factura_suscripcion_id"`
	basemodel.Base
	Periodo           time.Time `json:"periodo"`
	Monto             float64   `json:"monto"`
	FechaVencimiento  time.Time `json:"fecha_vencimiento"`
	ClaveIdempotencia string    `json:"clave_idempotencia"`
	SuscripcionId     int       `json:"suscripcion_id"`
}
