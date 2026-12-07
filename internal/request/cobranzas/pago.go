package request

import (
	"errors"
	"strings"
	"time"
)

type PagoInsertRequest struct {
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

func (r PagoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validatePagoFields(r.Monto, r.MetodoPago, r.ComunidadId, r.UnidadId, r.ReportadoPor, r.FechaReporte, r.CuentaReceptoraId, r.Estado)
}

type PagoUpdateRequest struct {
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
	MotivoRechazo     *string    `json:"motivo_rechazo"`
	FechaPago         *time.Time `json:"fecha_pago"`
	ReversaDeId       *int       `json:"reversa_de_id"`
	Estado            string     `json:"estado"`
}

func (r PagoUpdateRequest) Validate() error {
	return validatePagoFields(r.Monto, r.MetodoPago, r.ComunidadId, r.UnidadId, r.ReportadoPor, r.FechaReporte, r.CuentaReceptoraId, r.Estado)
}

// validatePagoFields: referencia, confirmacion, revision, motivo_rechazo,
// fecha_pago y reversa_de_id son opcionales (10.3, maquina de estados 11.9).
func validatePagoFields(monto float64, metodoPago string, comunidadId int, unidadId int, reportadoPor int, fechaReporte time.Time, cuentaReceptoraId int, estado string) error {
	if monto <= 0 {
		return errors.New("monto must be greater than zero")
	}
	if strings.TrimSpace(metodoPago) == "" {
		return errors.New("metodo_pago is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if unidadId <= 0 {
		return errors.New("unidad_id is required")
	}
	if reportadoPor <= 0 {
		return errors.New("reportado_por is required")
	}
	if fechaReporte.IsZero() {
		return errors.New("fecha_reporte is required")
	}
	if cuentaReceptoraId <= 0 {
		return errors.New("cuenta_receptora_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
