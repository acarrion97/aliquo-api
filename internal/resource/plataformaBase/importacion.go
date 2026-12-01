package resource

import "github.com/acarrion97/aliquo-api/internal/model/plataformaBase"

type ImportacionResource struct {
	ID          int               `json:"importacion_id"`
	Tipo        string            `json:"tipo"`
	AdjuntoId   int               `json:"adjunto_id"`
	FilasTotal  int               `json:"filas_total"`
	FilasOk     int               `json:"filas_ok"`
	FilasError  int               `json:"filas_error"`
	ComunidadId string            `json:"comunidad_id"`
	Comunidad   ComunidadResource `json:"comunidad"`
}

func NewImportacionResource(importacion model.Importacion, comunidad model.Comunidad) ImportacionResource {
	return ImportacionResource{
		ID:          importacion.ImportacionId,
		Tipo:        importacion.Tipo,
		AdjuntoId:   importacion.AdjuntoId,
		FilasTotal:  importacion.FilasTotal,
		FilasOk:     importacion.FilasOk,
		FilasError:  importacion.FilasError,
		ComunidadId: importacion.ComunidadId,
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
