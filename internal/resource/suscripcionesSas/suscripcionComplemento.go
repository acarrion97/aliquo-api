package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/suscripcionesSas"
)

type SuscripcionComplementoResource struct {
	ID              int        `json:"suscripcion_complemento_id"`
	SuscripcionId   int        `json:"suscripcion_id"`
	ComunidadId     int        `json:"comunidad_id"`
	CodigoModulo    string     `json:"codigo_modulo"`
	LimiteGaritas   int        `json:"limite_garitas"`
	LimiteQrMensual *int       `json:"limite_qr_mensual"`
	PrecioMensual   *float64   `json:"precio_mensual"`
	FechaInicio     time.Time  `json:"fecha_inicio"`
	FechaFin        *time.Time `json:"fecha_fin"`
	Estado          string     `json:"estado"`
}

func NewSuscripcionComplementoResource(complemento model.SuscripcionComplemento) SuscripcionComplementoResource {
	return SuscripcionComplementoResource{
		ID:              complemento.SuscripcionComplementoId,
		SuscripcionId:   complemento.SuscripcionId,
		ComunidadId:     complemento.ComunidadId,
		CodigoModulo:    complemento.CodigoModulo,
		LimiteGaritas:   complemento.LimiteGaritas,
		LimiteQrMensual: complemento.LimiteQrMensual,
		PrecioMensual:   complemento.PrecioMensual,
		FechaInicio:     complemento.FechaInicio,
		FechaFin:        complemento.FechaFin,
		Estado:          complemento.Estado,
	}
}
