package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// MediaAcceso: evidencia opcional vinculada a un evento de acceso, con
// politica de retencion (Documento Maestro v2.3, seccion 10.4).
type MediaAcceso struct {
	MediaAccesoId int `json:"media_acceso_id"`
	basemodel.Base
	TipoArchivo    string    `json:"tipo_archivo"`
	ConservarHasta time.Time `json:"conservar_hasta"`
	EventoAccesoId int       `json:"evento_acceso_id"`
	AdjuntoId      int       `json:"adjunto_id"`
	ComunidadId    int       `json:"comunidad_id"`
}
