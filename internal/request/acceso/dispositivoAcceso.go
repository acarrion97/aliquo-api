package request

import (
	"errors"
	"strings"
	"time"
)

type DispositivoAccesoInsertRequest struct {
	ID             int        `json:"dispositivo_acceso_id"`
	Codigo         string     `json:"codigo"`
	Nombre         string     `json:"nombre"`
	PuntoAccesoId  int        `json:"punto_acceso_id"`
	ComunidadId    int        `json:"comunidad_id"`
	RevocadoEn     *time.Time `json:"revocado_en"`
	UltimaConexion *time.Time `json:"ultima_conexion"`
	Estado         string     `json:"estado"`
}

func (r DispositivoAccesoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateDispositivoAccesoFields(r.Codigo, r.Nombre, r.PuntoAccesoId, r.ComunidadId, r.Estado)
}

type DispositivoAccesoUpdateRequest struct {
	Codigo         string     `json:"codigo"`
	Nombre         string     `json:"nombre"`
	PuntoAccesoId  int        `json:"punto_acceso_id"`
	ComunidadId    int        `json:"comunidad_id"`
	RevocadoEn     *time.Time `json:"revocado_en"`
	UltimaConexion *time.Time `json:"ultima_conexion"`
	Estado         string     `json:"estado"`
}

func (r DispositivoAccesoUpdateRequest) Validate() error {
	return validateDispositivoAccesoFields(r.Codigo, r.Nombre, r.PuntoAccesoId, r.ComunidadId, r.Estado)
}

// validateDispositivoAccesoFields: revocado_en y ultima_conexion son
// opcionales; se llenan al revocar y en cada conexion (10.4).
func validateDispositivoAccesoFields(codigo string, nombre string, puntoAccesoId int, comunidadId int, estado string) error {
	if strings.TrimSpace(codigo) == "" {
		return errors.New("codigo is required")
	}
	if strings.TrimSpace(nombre) == "" {
		return errors.New("nombre is required")
	}
	if puntoAccesoId <= 0 {
		return errors.New("punto_acceso_id is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
