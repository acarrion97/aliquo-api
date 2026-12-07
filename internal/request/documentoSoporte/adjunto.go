package request

import (
	"errors"
	"strings"
	"time"
)

type AdjuntoInsertRequest struct {
	ID             int        `json:"adjunto_id"`
	StoragePath    string     `json:"storage_path"`
	MimeType       string     `json:"mime_type"`
	Tamanio        int64      `json:"tamanio"`
	DocumentoId    *int       `json:"documento_id"`
	ComunidadId    int        `json:"comunidad_id"`
	Checksum       string     `json:"checksum"`
	EstadoEscaneo  string     `json:"estado_escaneo"`
	SubidoPor      int        `json:"subido_por"`
	PagoId         *int       `json:"pago_id"`
	ConservarHasta *time.Time `json:"conservar_hasta"`
	Estado         string     `json:"estado"`
}

func (r AdjuntoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateAdjuntoFields(r.StoragePath, r.MimeType, r.Tamanio, r.ComunidadId, r.Checksum, r.EstadoEscaneo, r.SubidoPor, r.Estado)
}

type AdjuntoUpdateRequest struct {
	StoragePath    string     `json:"storage_path"`
	MimeType       string     `json:"mime_type"`
	Tamanio        int64      `json:"tamanio"`
	DocumentoId    *int       `json:"documento_id"`
	ComunidadId    int        `json:"comunidad_id"`
	Checksum       string     `json:"checksum"`
	EstadoEscaneo  string     `json:"estado_escaneo"`
	SubidoPor      int        `json:"subido_por"`
	PagoId         *int       `json:"pago_id"`
	ConservarHasta *time.Time `json:"conservar_hasta"`
	Estado         string     `json:"estado"`
}

func (r AdjuntoUpdateRequest) Validate() error {
	return validateAdjuntoFields(r.StoragePath, r.MimeType, r.Tamanio, r.ComunidadId, r.Checksum, r.EstadoEscaneo, r.SubidoPor, r.Estado)
}

// validateAdjuntoFields: documento_id y pago_id son opcionales (10.5); la
// huella checksum viaja hasheada/normalizada, nunca el contenido del archivo.
func validateAdjuntoFields(storagePath string, mimeType string, tamanio int64, comunidadId int, checksum string, estadoEscaneo string, subidoPor int, estado string) error {
	if strings.TrimSpace(storagePath) == "" {
		return errors.New("storage_path is required")
	}
	if len(storagePath) > 255 {
		return errors.New("storage_path must be at most 255 characters")
	}
	if strings.TrimSpace(mimeType) == "" {
		return errors.New("mime_type is required")
	}
	if len(mimeType) > 100 {
		return errors.New("mime_type must be at most 100 characters")
	}
	if tamanio <= 0 {
		return errors.New("tamanio is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(checksum) == "" {
		return errors.New("checksum is required")
	}
	if len(checksum) > 64 {
		return errors.New("checksum must be at most 64 characters")
	}
	if strings.TrimSpace(estadoEscaneo) == "" {
		return errors.New("estado_escaneo is required")
	}
	if subidoPor <= 0 {
		return errors.New("subido_por is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	return nil
}
