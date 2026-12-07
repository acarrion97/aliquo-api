package resource

import model "github.com/acarrion97/aliquo-api/internal/model/suscripcionesSas"

type CaracteristicaResource struct {
	ID           int    `json:"caracteristica_id"`
	Codigo       string `json:"codigo"`
	Nombre       string `json:"nombre"`
	UnidadMedida string `json:"unidad_medida"`
	Estado       string `json:"estado"`
}

func NewCaracteristicaResource(caracteristica model.Caracteristica) CaracteristicaResource {
	return CaracteristicaResource{
		ID:           caracteristica.CaracteristicaId,
		Codigo:       caracteristica.Codigo,
		Nombre:       caracteristica.Nombre,
		UnidadMedida: caracteristica.UnidadMedida,
		Estado:       caracteristica.Estado,
	}
}
