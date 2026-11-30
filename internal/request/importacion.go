package request

import (
	"errors"
	"strings"
)

type ImportacionInsertRequest struct {
	ID          string `json:"importacion_id"`
	Tipo        string `json:"tipo"`
	AdjuntoId   int    `json:"adjunto_id"`
	FilasTotal  int    `json:"filas_total"`
	FilasOk     int    `json:"filas_ok"`
	FilasError  int    `json:"filas_error"`
	ComunidadId string `json:"comunidad_id"`
}

func (r ImportacionInsertRequest) Validate() error {
	if r.ID != "" && strings.TrimSpace(r.ID) == "" {
		return errors.New("id must not be blank")
	}
	return validateImportacionFields(r.Tipo, r.AdjuntoId, r.FilasTotal, r.FilasOk, r.FilasError, r.ComunidadId)
}

type ImportacionUpdateRequest struct {
	Tipo        string `json:"tipo"`
	AdjuntoId   int    `json:"adjunto_id"`
	FilasTotal  int    `json:"filas_total"`
	FilasOk     int    `json:"filas_ok"`
	FilasError  int    `json:"filas_error"`
	ComunidadId string `json:"comunidad_id"`
}

func (r ImportacionUpdateRequest) Validate() error {
	return validateImportacionFields(r.Tipo, r.AdjuntoId, r.FilasTotal, r.FilasOk, r.FilasError, r.ComunidadId)
}

func validateImportacionFields(tipo string, adjuntoId int, filasTotal int, filasOk int, filasError int, comunidadId string) error {
	if strings.TrimSpace(tipo) == "" {
		return errors.New("tipo is required")
	}
	if adjuntoId == 0 {
		return errors.New("adjunto_id is required")
	}
	if filasTotal == 0 {
		return errors.New("filas_total is required")
	}
	if filasOk == 0 {
		return errors.New("filas_ok is required")
	}
	if filasError == 0 {
		return errors.New("filas_error is required")
	}
	if strings.TrimSpace(comunidadId) == "" {
		return errors.New("comunidad_id is required")
	}
	return nil
}
