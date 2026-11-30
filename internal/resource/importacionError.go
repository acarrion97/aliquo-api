package resource

import "github.com/henvisi-1994/api-golang/internal/model"

type ImportacionErrorResource struct {
	ID            int    `json:"importacionerror_id"`
	Fila          string `json:"fila"`
	Campo         string `json:"campo"`
	Codigo        string `json:"codigo"`
	Mensaje       string `json:"mensaje"`
	ImportacionID string `json:"importacion_id"`
}

func NewImportacionErrorResource(importacionerror model.ImportacionError, empresa model.Empresa) ImportacionErrorResource {
	return ImportacionErrorResource{
		ID:            importacionerror.ImportacionErrorId,
		Fila:          importacionerror.Fila,
		Campo:         importacionerror.Campo,
		Codigo:        importacionerror.Codigo,
		Mensaje:       importacionerror.Mensaje,
		ImportacionID: importacionerror.ImportacionID,
	}
}
