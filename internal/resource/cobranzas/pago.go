package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/cobranzas"
)

type PagoResource struct {
	ID                int        `json:"pago_id"`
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
	Estado            string     `json:"estado"`
}

func NewPagoResource(pago model.Pago) PagoResource {
	return PagoResource{
		ID:                pago.PagoId,
		Monto:             pago.Monto,
		MetodoPago:        pago.MetodoPago,
		Referencia:        pago.Referencia,
		FechaConfirmacion: pago.FechaConfirmacion,
		ComunidadId:       pago.ComunidadId,
		UnidadId:          pago.UnidadId,
		ReportadoPor:      pago.ReportadoPor,
		RevisadoPor:       pago.RevisadoPor,
		FechaReporte:      pago.FechaReporte,
		FechaRevision:     pago.FechaRevision,
		CuentaReceptoraId: pago.CuentaReceptoraId,
		ClaveIdempotencia: pago.ClaveIdempotencia,
		MotivoRechazo:     pago.MotivoRechazo,
		FechaPago:         pago.FechaPago,
		ReversaDeId:       pago.ReversaDeId,
		Estado:            pago.Estado,
	}
}
