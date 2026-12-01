package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

type Unidad struct {
	UnidadId int `json:"unidad_id"`
	basemodel.Base
	Nombre                string  `json:"nombre"`
	Codigo                string  `json:"codigo"`
	MontoBase             float64 `json:"monto_base"`
	ComunidadId           int     `json:"comunidad_id"`
	DiaVencimientoDefecto int16   `json:"dia_vencimiento_defecto"`
	TorreBloque           string  `json:"torre_bloque"`
}
