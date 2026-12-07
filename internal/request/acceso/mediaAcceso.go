package request

import (
	"errors"
	"strings"
	"time"
)

type MediaAccesoInsertRequest struct {
	ID             int       `json:"media_acceso_id"`
	TipoArchivo    string    `json:"tipo_archivo"`
	ConservarHasta time.Time `json:"conservar_hasta"`
	EventoAccesoId int       `json:"evento_acceso_id"`
	AdjuntoId      int       `json:"adjunto_id"`
	ComunidadId    int       `json:"comunidad_id"`
	Estado         string    `json:"estado"`
}

func (r MediaAccesoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateMediaAccesoFields(r.TipoArchivo, r.ConservarHasta, r.EventoAccesoId, r.AdjuntoId, r.ComunidadId, r.Estado)
}

type MediaAccesoUpdateRequest struct {
	TipoArchivo    string    `json:"tipo_archivo"`
	ConservarHasta time.Time `json:"conservar_hasta"`
	EventoAccesoId int       `json:"evento_acceso_id"`
	AdjuntoId      int       `json:"adjunto_id"`
	ComunidadId    int       `json:"comunidad_id"`
	Estado         string    `json:"estado"`
}

func (r MediaAccesoUpdateRequest) Validate() error {
	return validateMediaAccesoFields(r.TipoArchivo, r.ConservarHasta, r.EventoAccesoId, r.AdjuntoId, r.ComunidadId, r.Estado)
}

// validateMediaAccesoFields: adjunto_id apunta a adjuntos, tabla del dominio
// 06 todavia sin crear (10.4).
func validateMediaAccesoFields(tipoArchivo string, conservarHasta time.Time, eventoAccesoId int, adjuntoId int, comunidadId int, estado string) error {
	if strings.TrimSpace(tipoArchivo) == "" {
		return errors.New("tipo_archivo is required")
	}
	if conservarHasta.IsZero() {
		return errors.New("conservar_hasta is required")
	}
	if eventoAccesoId <= 0 {
		return errors.New("evento_acceso_id is required")
	}
	if adjuntoId <= 0 {
		return errors.New("adjunto_id is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
