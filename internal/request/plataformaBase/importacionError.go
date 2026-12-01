package request

import (
	"errors"
	"strings"
)

type ImportacionErrorInsertRequest struct {
	ID            string `json:"importacion_error_id"`
	Fila          string `json:"fila"`
	Campo         string `json:"campo"`
	Codigo        string `json:"codigo"`
	Mensaje       string `json:"mensaje"`
	ImportacionID int    `json:"importacion_id"`
}

func (r ImportacionErrorInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validateImportacionErrorFields(r.Campo, r.Codigo, r.Mensaje, r.ImportacionID)
}

type ImportacionErrorUpdateRequest struct {
	Fila          string `json:"fila"`
	Campo         string `json:"campo"`
	Codigo        string `json:"codigo"`
	Mensaje       string `json:"mensaje"`
	ImportacionID int    `json:"importacion_id"`
}

func (r ImportacionErrorUpdateRequest) Validate() error {
	return validateImportacionErrorFields(r.Campo, r.Codigo, r.Mensaje, r.ImportacionID)
}

func validateImportacionErrorFields(campo string, codigo string, mensaje string, importacionID int) error {
	if strings.TrimSpace(campo) == "" {
		return errors.New("campo is required")
	}
	if strings.TrimSpace(codigo) == "" {
		return errors.New("codigo is required")
	}
	if strings.TrimSpace(mensaje) == "" {
		return errors.New("mensaje is required")
	}
	if importacionID == 0 {
		return errors.New("importacion_id is required")
	}

	return nil
}
