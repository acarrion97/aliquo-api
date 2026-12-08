package model

import (
	"time"
)

// ConsentimientoNotificacion: preferencias o consentimientos por persona y
// canal (Documento Maestro v2.3, seccion 10.6).
type ConsentimientoNotificacion struct {
	ConsentimientoNotificacionId int       `json:"consentimiento_notificacion_id"`
	ComunidadId                  int       `json:"comunidad_id"`
	PersonaId                    int       `json:"persona_id"`
	Canal                        string    `json:"canal"`
	Otorgado                     bool      `json:"otorgado"`
	Fuente                       string    `json:"fuente"`
	FechaRegistro                time.Time `json:"fecha_registro"`
}
