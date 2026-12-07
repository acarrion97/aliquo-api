package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

// CreditoUnidad: excedente de pago a favor de una unidad con saldo
// reconciliable (Documento Maestro v2.3, seccion 10.3).
type CreditoUnidad struct {
	CreditoUnidadId int `json:"credito_unidad_id"`
	basemodel.Base
	UnidadId          int     `json:"unidad_id"`
	MontoOriginal     float64 `json:"monto_original"`
	Saldo             float64 `json:"saldo"`
	ComunidadId       int     `json:"comunidad_id"`
	PagoId            int     `json:"pago_id"`
	ClaveIdempotencia string  `json:"clave_idempotencia"`
}
