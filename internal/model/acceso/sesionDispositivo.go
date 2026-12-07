package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// SesionDispositivo: sesion operativa de un usuario en un dispositivo
// registrado (Documento Maestro v2.3, seccion 10.4).
type SesionDispositivo struct {
	SesionDispositivoId int `json:"sesion_dispositivo_id"`
	basemodel.Base
	DispositivoAccesoId int        `json:"dispositivo_acceso_id"`
	ComunidadId         int        `json:"comunidad_id"`
	UsuarioId           int        `json:"usuario_id"`
	Inicio              time.Time  `json:"inicio"`
	Fin                 *time.Time `json:"fin"`
	Ip                  string     `json:"ip"`
	UserAgent           string     `json:"user_agent"`
	MotivoCierre        *string    `json:"motivo_cierre"`
}
