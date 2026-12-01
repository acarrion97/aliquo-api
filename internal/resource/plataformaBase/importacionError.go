package resource

import model "github.com/acarrion97/aliquo-api/internal/model/plataformaBase"

type ImportacionErrorResource struct {
	ID            int    `json:"importacion_error_id"`
	Fila          string `json:"fila"`
	Campo         string `json:"campo"`
	Codigo        string `json:"codigo"`
	Mensaje       string `json:"mensaje"`
	ImportacionID string `json:"importacion_id"`
}

func NewImportacionErrorResource(importacionerror model.ImportacionError, empresa model.Empresa) ImportacionErrorResource {
	return ImportacionErrorResource{
		ID:            importacionerror.ImportacionErrordId,
		Fila:          importacionerror.Fila,
		Campo:         importacionerror.Campo,
		Codigo:        importacionerror.Codigo,
		Mensaje:       importacionerror.Mensaje,
		ImportacionID: importacionerror.ImportacionID,
	}
}
