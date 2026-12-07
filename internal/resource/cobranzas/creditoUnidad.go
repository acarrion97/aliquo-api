package resource

import model "github.com/acarrion97/aliquo-api/internal/model/cobranzas"

type CreditoUnidadResource struct {
	ID                int     `json:"credito_unidad_id"`
	UnidadId          int     `json:"unidad_id"`
	MontoOriginal     float64 `json:"monto_original"`
	Saldo             float64 `json:"saldo"`
	ComunidadId       int     `json:"comunidad_id"`
	PagoId            int     `json:"pago_id"`
	ClaveIdempotencia string  `json:"clave_idempotencia"`
	Estado            string  `json:"estado"`
}

func NewCreditoUnidadResource(credito model.CreditoUnidad) CreditoUnidadResource {
	return CreditoUnidadResource{
		ID:                credito.CreditoUnidadId,
		UnidadId:          credito.UnidadId,
		MontoOriginal:     credito.MontoOriginal,
		Saldo:             credito.Saldo,
		ComunidadId:       credito.ComunidadId,
		PagoId:            credito.PagoId,
		ClaveIdempotencia: credito.ClaveIdempotencia,
		Estado:            credito.Estado,
	}
}
