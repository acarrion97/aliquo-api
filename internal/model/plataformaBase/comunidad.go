package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

type Comunidad struct {
	ComunidadId int `json:"comunidad_id"`
	basemodel.Base
	Nombre                string `json:"nombre"`
	Ruc                   string `json:"ruc"`
	RazonSocial           string `json:"razon_social"`
	DiaVencimientoDefecto string `json:"dia_vencimiento_defecto"`
	ZonaHoraria           string `json:"zona_horaria"`
	MoraHabilitada        bool   `json:"mora_habilitada"`
	EmpresaID             string `json:"empresa_id"`
}
