package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

// AjusteCargo: correccion justificada sobre cargos emitidos
// (Documento Maestro v2.3, seccion 10.3).
type AjusteCargo struct {
	AjusteCargoId int `json:"ajuste_cargo_id"`
	basemodel.Base
	TipoAjuste  string  `json:"tipo_ajuste"`
	Monto       float64 `json:"monto"`
	Razon       string  `json:"razon"`
	CargoId     int     `json:"cargo_id"`
	CreadoPor   int     `json:"creado_por"`
	ComunidadId int     `json:"comunidad_id"`
}
