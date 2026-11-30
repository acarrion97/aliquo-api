package request

import (
	"errors"
	"strings"
)

type UnidadInsertRequest struct {
	ID                    string  `json:"unidad_id"`
	Nombre                string  `json:"nombre"`
	Codigo                string  `json:"codigo"`
	MontoBase             float64 `json:"monto_base"`
	ComunidadId           int     `json:"comunidad_id"`
	DiaVencimientoDefecto int16   `json:"dia_vencimiento_defecto"`
	TorreBloque           string  `json:"torre_bloque"`
}

func (r UnidadInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validateUnidadFields(r.Nombre, r.Codigo, r.MontoBase, r.ComunidadId, r.DiaVencimientoDefecto, r.TorreBloque)
}

type UnidadUpdateRequest struct {
	Nombre                string  `json:"nombre"`
	Codigo                string  `json:"codigo"`
	MontoBase             float64 `json:"monto_base"`
	ComunidadId           int     `json:"comunidad_id"`
	DiaVencimientoDefecto int16   `json:"dia_vencimiento_defecto"`
	TorreBloque           string  `json:"torre_bloque"`
}

func (r UnidadUpdateRequest) Validate() error {
	return validateUnidadFields(r.Nombre, r.Codigo, r.MontoBase, r.ComunidadId, r.DiaVencimientoDefecto, r.TorreBloque)
}

func validateUnidadFields(nombre string, codigo string, montoBase float64, comunidadId int, diaVencimientoDefecto int16, torreBloque string) error {
	if strings.TrimSpace(nombre) == "" {
		return errors.New("nombre is required")
	}
	if strings.TrimSpace(codigo) == "" {
		return errors.New("codigo is required")
	}
	return nil
}
