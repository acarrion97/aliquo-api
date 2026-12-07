package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/acceso"
)

type MediaAccesoResource struct {
	ID             int       `json:"media_acceso_id"`
	TipoArchivo    string    `json:"tipo_archivo"`
	ConservarHasta time.Time `json:"conservar_hasta"`
	EventoAccesoId int       `json:"evento_acceso_id"`
	AdjuntoId      int       `json:"adjunto_id"`
	ComunidadId    int       `json:"comunidad_id"`
	Estado         string    `json:"estado"`
}

func NewMediaAccesoResource(media model.MediaAcceso) MediaAccesoResource {
	return MediaAccesoResource{
		ID:             media.MediaAccesoId,
		TipoArchivo:    media.TipoArchivo,
		ConservarHasta: media.ConservarHasta,
		EventoAccesoId: media.EventoAccesoId,
		AdjuntoId:      media.AdjuntoId,
		ComunidadId:    media.ComunidadId,
		Estado:         media.Estado,
	}
}
