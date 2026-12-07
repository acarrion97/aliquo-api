package request

import (
	"errors"
	"strings"
)

type PuntoAccesoInsertRequest struct {
	ID          int    `json:"punto_acceso_id"`
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	Direccion   string `json:"direccion"`
	ComunidadId int    `json:"comunidad_id"`
	Estado      string `json:"estado"`
}

func (r PuntoAccesoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validatePuntoAccesoFields(r.Nombre, r.Tipo, r.Direccion, r.ComunidadId, r.Estado)
}

type PuntoAccesoUpdateRequest struct {
	Nombre      string `json:"nombre"`
	Tipo        string `json:"tipo"`
	Direccion   string `json:"direccion"`
	ComunidadId int    `json:"comunidad_id"`
	Estado      string `json:"estado"`
}

func (r PuntoAccesoUpdateRequest) Validate() error {
	return validatePuntoAccesoFields(r.Nombre, r.Tipo, r.Direccion, r.ComunidadId, r.Estado)
}

func validatePuntoAccesoFields(nombre string, tipo string, direccion string, comunidadId int, estado string) error {
	if strings.TrimSpace(nombre) == "" {
		return errors.New("nombre is required")
	}
	if strings.TrimSpace(tipo) == "" {
		return errors.New("tipo is required")
	}
	if strings.TrimSpace(direccion) == "" {
		return errors.New("direccion is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
