package resource

import model "github.com/acarrion97/aliquo-api/internal/model/acceso"

type VisitanteResource struct {
	ID                   int     `json:"visitante_id"`
	Nombres              string  `json:"nombres"`
	Apellidos            string  `json:"apellidos"`
	TipoVisitante        string  `json:"tipo_visitante"`
	TelefonoContacto     *string `json:"telefono_contacto"`
	NumeroIdentificacion *string `json:"numero_identificacion"`
	TipoIdentificacion   *string `json:"tipo_identificacion"`
	ComunidadId          int     `json:"comunidad_id"`
	Estado               string  `json:"estado"`
}

func NewVisitanteResource(visitante model.Visitante) VisitanteResource {
	return VisitanteResource{
		ID:                   visitante.VisitanteId,
		Nombres:              visitante.Nombres,
		Apellidos:            visitante.Apellidos,
		TipoVisitante:        visitante.TipoVisitante,
		TelefonoContacto:     visitante.TelefonoContacto,
		NumeroIdentificacion: visitante.NumeroIdentificacion,
		TipoIdentificacion:   visitante.TipoIdentificacion,
		ComunidadId:          visitante.ComunidadId,
		Estado:               visitante.Estado,
	}
}
