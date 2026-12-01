package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

import "time"

type RelacionUnidad struct {
	RelacionUnidadID int `json:"relacion_unidad_id"`
	basemodel.Base
	PersonaID         int        `json:"persona_id"`
	UnidadID          int        `json:"unidad_id"`
	Tipo              string     `json:"tipo"`
	FechaInicio       time.Time  `json:"fecha_inicio"`
	FechaFin          *time.Time `json:"fecha_fin,omitempty"` // Puntero por si la fecha fin puede ser nula (NULL)
	EsResponsablePago bool       `json:"es_responsable_pago"`
	ComunidadID       string     `json:"comunidad_id"`
	PuedeInvitar      bool       `json:"puede_invitar"`
}
