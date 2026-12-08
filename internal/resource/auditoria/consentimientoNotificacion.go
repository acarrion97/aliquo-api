package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/auditoria"
)

type ConsentimientoNotificacionResource struct {
	ID            int       `json:"consentimiento_notificacion_id"`
	ComunidadId   int       `json:"comunidad_id"`
	PersonaId     int       `json:"persona_id"`
	Canal         string    `json:"canal"`
	Otorgado      bool      `json:"otorgado"`
	Fuente        string    `json:"fuente"`
	FechaRegistro time.Time `json:"fecha_registro"`
}

func NewConsentimientoNotificacionResource(consentimientoNotificacion model.ConsentimientoNotificacion) ConsentimientoNotificacionResource {
	return ConsentimientoNotificacionResource{
		ID:            consentimientoNotificacion.ConsentimientoNotificacionId,
		ComunidadId:   consentimientoNotificacion.ComunidadId,
		PersonaId:     consentimientoNotificacion.PersonaId,
		Canal:         consentimientoNotificacion.Canal,
		Otorgado:      consentimientoNotificacion.Otorgado,
		Fuente:        consentimientoNotificacion.Fuente,
		FechaRegistro: consentimientoNotificacion.FechaRegistro,
	}
}
