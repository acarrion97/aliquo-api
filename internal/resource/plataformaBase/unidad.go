package resource

import "github.com/acarrion97/aliquo-api/internal/model/plataformaBase"

type UnidadResource struct {
	ID                    int               `json:"unidad_id"`
	Nombre                string            `json:"nombre"`
	Codigo                string            `json:"codigo"`
	MontoBase             float64           `json:"monto_base"`
	ComunidadId           int               `json:"comunidad_id"`
	DiaVencimientoDefecto int16             `json:"dia_vencimiento_defecto"`
	TorreBloque           string            `json:"torre_bloque"`
	Comunidad             ComunidadResource `json:"comunidad"`
}

func NewUnidadResource(unidad model.Unidad, comunidad model.Comunidad) UnidadResource {
	return UnidadResource{
		ID:                    unidad.UnidadId,
		Nombre:                unidad.Nombre,
		Codigo:                unidad.Codigo,
		MontoBase:             unidad.MontoBase,
		ComunidadId:           unidad.ComunidadId,
		DiaVencimientoDefecto: unidad.DiaVencimientoDefecto,
		TorreBloque:           unidad.TorreBloque,
		Comunidad: ComunidadResource{
			ID:                    comunidad.ComunidadId,
			Nombre:                comunidad.Nombre,
			Ruc:                   comunidad.Ruc,
			RazonSocial:           comunidad.RazonSocial,
			DiaVencimientoDefecto: comunidad.DiaVencimientoDefecto,
			ZonaHoraria:           comunidad.ZonaHoraria,
			MoraHabilitada:        comunidad.MoraHabilitada,
			EmpresaID:             comunidad.EmpresaID,
		},
	}
}
