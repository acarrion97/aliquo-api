package resource

import "github.com/henvisi-1994/api-golang/internal/model"

type ComunidadResource struct {
	ID                    int             `json:"comunidad_id"`
	Nombre                string          `json:"nombre"`
	Ruc                   string          `json:"ruc"`
	RazonSocial           string          `json:"razon_social"`
	DiaVencimientoDefecto string          `json:"dia_vencimiento_defecto"`
	ZonaHoraria           string          `json:"zona_horaria"`
	MoraHabilitada        bool            `json:"mora_habilitada"`
	EmpresaID             string          `json:"empresa_id"`
	Empresa               EmpresaResource `json:"empresa"`
}

func NewComunidadResource(comunidad model.Comunidad, empresa model.Empresa) ComunidadResource {
	return ComunidadResource{
		ID:                    comunidad.ComunidadId,
		Nombre:                comunidad.Nombre,
		Ruc:                   comunidad.Ruc,
		RazonSocial:           comunidad.RazonSocial,
		DiaVencimientoDefecto: comunidad.DiaVencimientoDefecto,
		ZonaHoraria:           comunidad.ZonaHoraria,
		MoraHabilitada:        comunidad.MoraHabilitada,
		EmpresaID:             comunidad.EmpresaID,
		Empresa: EmpresaResource{empresa.EmpresaId,
			empresa.NombreComercial,
			empresa.RazonSocial,
			empresa.Ruc},
	}
}
