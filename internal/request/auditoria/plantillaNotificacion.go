package request

import (
	"errors"
	"strings"
)

type PlantillaNotificacionInsertRequest struct {
	ID          int    `json:"plantilla_notificacion_id"`
	Codigo      string `json:"codigo"`
	Canal       string `json:"canal"`
	Asunto      string `json:"asunto"`
	Cuerpo      string `json:"cuerpo"`
	ComunidadId int    `json:"comunidad_id"`
}

func (r PlantillaNotificacionInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validatePlantillaNotificacionFields(r.ComunidadId, r.Codigo, r.Canal, r.Asunto, r.Cuerpo)
}

type PlantillaNotificacionUpdateRequest struct {
	Codigo      string `json:"codigo"`
	Canal       string `json:"canal"`
	Asunto      string `json:"asunto"`
	Cuerpo      string `json:"cuerpo"`
	ComunidadId int    `json:"comunidad_id"`
}

func (r PlantillaNotificacionUpdateRequest) Validate() error {
	return validatePlantillaNotificacionFields(r.ComunidadId, r.Codigo, r.Canal, r.Asunto, r.Cuerpo)
}

func validatePlantillaNotificacionFields(comunidadId int, codigo string, canal string, asunto string, cuerpo string) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(codigo) == "" {
		return errors.New("codigo is required")
	}
	if strings.TrimSpace(canal) == "" {
		return errors.New("canal is required")
	}
	if strings.TrimSpace(asunto) == "" {
		return errors.New("asunto is required")
	}
	if strings.TrimSpace(cuerpo) == "" {
		return errors.New("cuerpo is required")
	}
	return nil
}
