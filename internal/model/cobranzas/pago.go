package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// Pago: reporte, revision, confirmacion y reversion de pagos de
// residentes (Documento Maestro v2.3, seccion 10.3).
type Pago struct {
	PagoId int `json:"pago_id"`
	basemodel.Base
	Monto             float64    `json:"monto"`
	MetodoPago        string     `json:"metodo_pago"`
	Referencia        *string    `json:"referencia"`
	FechaConfirmacion *time.Time `json:"fecha_confirmacion"`
	ComunidadId       int        `json:"comunidad_id"`
	UnidadId          int        `json:"unidad_id"`
	ReportadoPor      int        `json:"reportado_por"`
	RevisadoPor       *int       `json:"revisado_por"`
	FechaReporte      time.Time  `json:"fecha_reporte"`
	FechaRevision     *time.Time `json:"fecha_revision"`
	CuentaReceptoraId int        `json:"cuenta_receptora_id"`
	ClaveIdempotencia string     `json:"clave_idempotencia"`
	MotivoRechazo     *string    `json:"motivo_rechazo"`
	FechaPago         *time.Time `json:"fecha_pago"`
	ReversaDeId       *int       `json:"reversa_de_id"`
}
