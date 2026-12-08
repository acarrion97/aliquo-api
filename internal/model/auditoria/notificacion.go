package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// Notificacion: mensaje programado o generado para una comunidad
// (Documento Maestro v2.3, seccion 10.6).
// plantilla_notificacion_id y programada_para admiten nulos; la clave de
// idempotencia evita duplicados por reintento.
type Notificacion struct {
	NotificacionId int `json:"notificacion_id"`
	basemodel.Base
	Titulo                  string     `json:"titulo"`
	Tipo                    string     `json:"tipo"`
	Cuerpo                  string     `json:"cuerpo"`
	ComunidadId             int        `json:"comunidad_id"`
	PlantillaNotificacionId *int       `json:"plantilla_notificacion_id"`
	ProgramadaPara          *time.Time `json:"programada_para"`
	ClaveIdempotencia       string     `json:"clave_idempotencia"`
}
