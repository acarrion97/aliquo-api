package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/auditoria"
)

type NotificacionResource struct {
	ID                      int        `json:"notificacion_id"`
	Titulo                  string     `json:"titulo"`
	Tipo                    string     `json:"tipo"`
	Cuerpo                  string     `json:"cuerpo"`
	ComunidadId             int        `json:"comunidad_id"`
	PlantillaNotificacionId *int       `json:"plantilla_notificacion_id"`
	ProgramadaPara          *time.Time `json:"programada_para"`
	Estado                  string     `json:"estado"`
	FechaCreacion           time.Time  `json:"fecha_creacion"`
	FechaModificacion       time.Time  `json:"fecha_modificacion"`
	ClaveIdempotencia       string     `json:"clave_idempotencia"`
}

func NewNotificacionResource(notificacion model.Notificacion) NotificacionResource {
	return NotificacionResource{
		ID:                      notificacion.NotificacionId,
		Titulo:                  notificacion.Titulo,
		Tipo:                    notificacion.Tipo,
		Cuerpo:                  notificacion.Cuerpo,
		ComunidadId:             notificacion.ComunidadId,
		PlantillaNotificacionId: notificacion.PlantillaNotificacionId,
		ProgramadaPara:          notificacion.ProgramadaPara,
		Estado:                  notificacion.Estado,
		FechaCreacion:           notificacion.FechaCreacion,
		FechaModificacion:       notificacion.FechaActualizacion,
		ClaveIdempotencia:       notificacion.ClaveIdempotencia,
	}
}
