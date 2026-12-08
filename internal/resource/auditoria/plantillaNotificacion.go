package resource

import (
	model "github.com/acarrion97/aliquo-api/internal/model/auditoria"
)

type PlantillaNotificacionResource struct {
	ID          int    `json:"auditoria_evento_id"`
	Codigo      string `json:"codigo"`
	Canal       string `json:"canal"`
	Asunto      string `json:"asunto"`
	Cuerpo      string `json:"cuerpo"`
	ComunidadId int    `json:"comunidad_id"`
}

func NewPlantillaNotificacionResource(plantillaNotificacion model.PlantillaNotificacion) PlantillaNotificacionResource {
	return PlantillaNotificacionResource{
		ID:          plantillaNotificacion.PlantillaNotificacionId,
		ComunidadId: plantillaNotificacion.ComunidadId,
		Asunto:      plantillaNotificacion.Asunto,
		Cuerpo:      plantillaNotificacion.Cuerpo,
		Codigo:      plantillaNotificacion.Codigo,
		Canal:       plantillaNotificacion.Canal,
	}
}
