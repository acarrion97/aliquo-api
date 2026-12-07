package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// Suscripcion: contrato SaaS de empresa/comunidad con plan y precio
// contratado (Documento Maestro v2.3, seccion 10.2).
type Suscripcion struct {
	SuscripcionId int `json:"suscripcion_id"`
	basemodel.Base
	FechaInicio         time.Time  `json:"fecha_inicio"`
	FechaFin            *time.Time `json:"fecha_fin"`
	EmpresaId           int        `json:"empresa_id"`
	ComunidadId         int        `json:"comunidad_id"`
	EstadoDeFacturacion string     `json:"estado_de_facturacion"`
	PlanSuscripcionId   int        `json:"plan_suscripcion_id"`
	PrecioContratado    float64    `json:"precio_contratado"`
}
