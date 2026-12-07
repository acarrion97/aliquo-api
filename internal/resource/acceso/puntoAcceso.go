package resource

import model "github.com/acarrion97/aliquo-api/internal/model/acceso"

type PuntoAccesoResource struct {
	ID          int    `json:"punto_acceso_id"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	Direccion   string `json:"direccion"`
	ComunidadId int    `json:"comunidad_id"`
	Estado      string `json:"estado"`
}

func NewPuntoAccesoResource(punto model.PuntoAcceso) PuntoAccesoResource {
	return PuntoAccesoResource{
		ID:          punto.PuntoAccesoId,
		Nombre:      punto.Nombre,
		Tipo:        punto.Tipo,
		Direccion:   punto.Direccion,
		ComunidadId: punto.ComunidadId,
		Estado:      punto.Estado,
	}
}
