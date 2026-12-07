package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

// AsignacionPago: distribucion de un pago hacia cargos; permite abonos
// y compensaciones (Documento Maestro v2.3, seccion 10.3).
type AsignacionPago struct {
	AsignacionPagoId int `json:"asignacion_pago_id"`
	basemodel.Base
	Monto             float64 `json:"monto"`
	PagoId            int     `json:"pago_id"`
	CargoId           int     `json:"cargo_id"`
	CreditoUnidadId   *int    `json:"credito_unidad_id"`
	ComunidadId       int     `json:"comunidad_id"`
	ReversaDeId       *int    `json:"reversa_de_id"`
	ClaveIdempotencia string  `json:"clave_idempotencia"`
}
