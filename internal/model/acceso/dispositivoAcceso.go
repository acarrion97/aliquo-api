package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// DispositivoAcceso: equipo de escano asignado a un punto de acceso
// (Documento Maestro v2.3, seccion 10.4).
type DispositivoAcceso struct {
	DispositivoAccesoId int `json:"dispositivo_acceso_id"`
	basemodel.Base
	Codigo         string     `json:"codigo"`
	Nombre         string     `json:"nombre"`
	PuntoAccesoId  int        `json:"punto_acceso_id"`
	ComunidadId    int        `json:"comunidad_id"`
	RevocadoEn     *time.Time `json:"revocado_en"`
	UltimaConexion *time.Time `json:"ultima_conexion"`
}
