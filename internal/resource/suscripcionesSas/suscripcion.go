package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/suscripcionesSas"
)

type SuscripcionResource struct {
	ID                  int        `json:"suscripcion_id"`
	FechaInicio         time.Time  `json:"fecha_inicio"`
	FechaFin            *time.Time `json:"fecha_fin"`
	EmpresaId           int        `json:"empresa_id"`
	ComunidadId         int        `json:"comunidad_id"`
	EstadoDeFacturacion string     `json:"estado_de_facturacion"`
	Estado              string     `json:"estado"`
	PlanSuscripcionId   int        `json:"plan_suscripcion_id"`
	PrecioContratado    float64    `json:"precio_contratado"`
}

func NewSuscripcionResource(suscripcion model.Suscripcion) SuscripcionResource {
	return SuscripcionResource{
		ID:                  suscripcion.SuscripcionId,
		FechaInicio:         suscripcion.FechaInicio,
		FechaFin:            suscripcion.FechaFin,
		EmpresaId:           suscripcion.EmpresaId,
		ComunidadId:         suscripcion.ComunidadId,
		EstadoDeFacturacion: suscripcion.EstadoDeFacturacion,
		Estado:              suscripcion.Estado,
		PlanSuscripcionId:   suscripcion.PlanSuscripcionId,
		PrecioContratado:    suscripcion.PrecioContratado,
	}
}
