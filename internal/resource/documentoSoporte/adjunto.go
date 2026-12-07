package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/documentoSoporte"
)

type AdjuntoResource struct {
	ID             int        `json:"adjunto_id"`
	Estado         string     `json:"estado"`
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
	FechaCreacion  time.Time  `json:"fecha_creacion"`
}

func NewAdjuntoResource(adjunto model.Adjunto) AdjuntoResource {
	return AdjuntoResource{
		ID:             adjunto.AdjuntoId,
		Estado:         adjunto.Estado,
		StoragePath:    adjunto.StoragePath,
		MimeType:       adjunto.MimeType,
		Tamanio:        adjunto.Tamanio,
		DocumentoId:    adjunto.DocumentoId,
		ComunidadId:    adjunto.ComunidadId,
		Checksum:       adjunto.Checksum,
		EstadoEscaneo:  adjunto.EstadoEscaneo,
		SubidoPor:      adjunto.SubidoPor,
		PagoId:         adjunto.PagoId,
		ConservarHasta: adjunto.ConservarHasta,
		FechaCreacion:  adjunto.FechaCreacion,
	}
}
