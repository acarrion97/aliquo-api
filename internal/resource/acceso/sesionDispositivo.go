package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/acceso"
)

type SesionDispositivoResource struct {
	ID                  int        `json:"sesion_dispositivo_id"`
	DispositivoAccesoId int        `json:"dispositivo_acceso_id"`
	ComunidadId         int        `json:"comunidad_id"`
	UsuarioId           int        `json:"usuario_id"`
	Inicio              time.Time  `json:"inicio"`
	Fin                 *time.Time `json:"fin"`
	Ip                  string     `json:"ip"`
	UserAgent           string     `json:"user_agent"`
	MotivoCierre        *string    `json:"motivo_cierre"`
	Estado              string     `json:"estado"`
}

func NewSesionDispositivoResource(sesion model.SesionDispositivo) SesionDispositivoResource {
	return SesionDispositivoResource{
		ID:                  sesion.SesionDispositivoId,
		DispositivoAccesoId: sesion.DispositivoAccesoId,
		ComunidadId:         sesion.ComunidadId,
		UsuarioId:           sesion.UsuarioId,
		Inicio:              sesion.Inicio,
		Fin:                 sesion.Fin,
		Ip:                  sesion.Ip,
		UserAgent:           sesion.UserAgent,
		MotivoCierre:        sesion.MotivoCierre,
		Estado:              sesion.Estado,
	}
}
