package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

// Visitante: datos minimos de visitantes de una comunidad
// (Documento Maestro v2.3, seccion 10.4).
type Visitante struct {
	VisitanteId int `json:"visitante_id"`
	basemodel.Base
	Nombres              string  `json:"nombres"`
	Apellidos            string  `json:"apellidos"`
	TipoVisitante        string  `json:"tipo_visitante"`
	TelefonoContacto     *string `json:"telefono_contacto"`
	NumeroIdentificacion *string `json:"numero_identificacion"`
	TipoIdentificacion   *string `json:"tipo_identificacion"`
	ComunidadId          int     `json:"comunidad_id"`
}
