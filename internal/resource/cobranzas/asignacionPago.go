package resource

import model "github.com/acarrion97/aliquo-api/internal/model/cobranzas"

type AsignacionPagoResource struct {
	ID                int     `json:"asignacion_pago_id"`
	Monto             float64 `json:"monto"`
	PagoId            int     `json:"pago_id"`
	CargoId           int     `json:"cargo_id"`
	CreditoUnidadId   *int    `json:"credito_unidad_id"`
	ComunidadId       int     `json:"comunidad_id"`
	ReversaDeId       *int    `json:"reversa_de_id"`
	ClaveIdempotencia string  `json:"clave_idempotencia"`
	Estado            string  `json:"estado"`
}

func NewAsignacionPagoResource(asignacion model.AsignacionPago) AsignacionPagoResource {
	return AsignacionPagoResource{
		ID:                asignacion.AsignacionPagoId,
		Monto:             asignacion.Monto,
		PagoId:            asignacion.PagoId,
		CargoId:           asignacion.CargoId,
		CreditoUnidadId:   asignacion.CreditoUnidadId,
		ComunidadId:       asignacion.ComunidadId,
		ReversaDeId:       asignacion.ReversaDeId,
		ClaveIdempotencia: asignacion.ClaveIdempotencia,
		Estado:            asignacion.Estado,
	}
}
