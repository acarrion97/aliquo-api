package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

// PlantillaNotificacion: plantilla por canal y comunidad para comunicaciones
// (Documento Maestro v2.3, seccion 10.6).
type PlantillaNotificacion struct {
	PlantillaNotificacionId int `json:"plantilla_notificacion_id"`
	basemodel.Base
	Codigo      string `json:"codigo"`
	Canal       string `json:"canal"`
	Asunto      string `json:"asunto"`
	Cuerpo      string `json:"cuerpo"`
	ComunidadId int    `json:"comunidad_id"`
}
