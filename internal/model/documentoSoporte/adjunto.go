package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// Adjunto: metadatos de archivos privados, comprobantes y evidencias
// (Documento Maestro v2.3, seccion 10.5). storage_path es una referencia
// privada al objeto almacenado, nunca una URL publica permanente.
type Adjunto struct {
	AdjuntoId int `json:"adjunto_id"`
	basemodel.Base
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
}
