package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/acceso"
)

type DispositivoAccesoResource struct {
	ID             int        `json:"dispositivo_acceso_id"`
	Codigo         string     `json:"codigo"`
	Nombre         string     `json:"nombre"`
	PuntoAccesoId  int        `json:"punto_acceso_id"`
	ComunidadId    int        `json:"comunidad_id"`
	RevocadoEn     *time.Time `json:"revocado_en"`
	UltimaConexion *time.Time `json:"ultima_conexion"`
	Estado         string     `json:"estado"`
}

func NewDispositivoAccesoResource(dispositivo model.DispositivoAcceso) DispositivoAccesoResource {
	return DispositivoAccesoResource{
		ID:             dispositivo.DispositivoAccesoId,
		Codigo:         dispositivo.Codigo,
		Nombre:         dispositivo.Nombre,
		PuntoAccesoId:  dispositivo.PuntoAccesoId,
		ComunidadId:    dispositivo.ComunidadId,
		RevocadoEn:     dispositivo.RevocadoEn,
		UltimaConexion: dispositivo.UltimaConexion,
		Estado:         dispositivo.Estado,
	}
}
