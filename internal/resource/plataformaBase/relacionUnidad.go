package resource

import (
	"time"

	"github.com/acarrion97/aliquo-api/internal/model/plataformaBase"
)

type RelacionUnidadResource struct {
	ID                int               `json:"relacion_unidad_id"`
	PersonaID         int               `json:"persona_id"`
	UnidadID          int               `json:"unidad_id"`
	Tipo              string            `json:"tipo"`
	FechaInicio       time.Time         `json:"fecha_inicio"`
	FechaFin          *time.Time        `json:"fecha_fin,omitempty"` // Puntero por si la fecha fin puede ser nula (NULL)
	EsResponsablePago bool              `json:"es_responsable_pago"`
	ComunidadID       string            `json:"comunidad_id"`
	PuedeInvitar      bool              `json:"puede_invitar"`
	Comunidad         ComunidadResource `json:"comunidad"`
	Persona           PersonaResource   `json:"persona"`
	Unidad            UnidadResource    `json:"unidad"`
}

func NewRelacionUnidadResource(relacion model.RelacionUnidad, comunidad ComunidadResource, persona PersonaResource, unidad UnidadResource) RelacionUnidadResource {
	return RelacionUnidadResource{
		ID:                relacion.RelacionUnidadID,
		PersonaID:         relacion.PersonaID,
		UnidadID:          relacion.UnidadID,
		Tipo:              relacion.Tipo,
		FechaInicio:       relacion.FechaInicio,
		FechaFin:          relacion.FechaFin,
		EsResponsablePago: relacion.EsResponsablePago,
		ComunidadID:       relacion.ComunidadID,
		PuedeInvitar:      relacion.PuedeInvitar,
		Comunidad: ComunidadResource{
			ID:     comunidad.ID,
			Nombre: comunidad.Nombre,
			Ruc:    comunidad.Ruc,
		},
		Persona: PersonaResource{
			ID:                   persona.ID,
			Nombres:              persona.Nombres,
			Apellidos:            persona.Apellidos,
			NumeroIdentificacion: persona.NumeroIdentificacion,
			Telefono:             persona.Telefono,
			Email:                persona.Email,
		},
		Unidad: UnidadResource{
			ID:     unidad.ID,
			Nombre: unidad.Nombre,
		},
	}
}
