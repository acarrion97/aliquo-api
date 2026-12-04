package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// SuscripcionComplemento: capacidades adicionales contratadas y su vigencia
// (Documento Maestro v2.3, seccion 10.2).
type SuscripcionComplemento struct {
	SuscripcionComplementoId int `json:"suscripcion_complemento_id"`
	basemodel.Base
	SuscripcionId   int        `json:"suscripcion_id"`
	ComunidadId     int        `json:"comunidad_id"`
	CodigoModulo    string     `json:"codigo_modulo"`
	LimiteGaritas   int        `json:"limite_garitas"`
	LimiteQrMensual *int       `json:"limite_qr_mensual"`
	PrecioMensual   *float64   `json:"precio_mensual"`
	FechaInicio     time.Time  `json:"fecha_inicio"`
	FechaFin        *time.Time `json:"fecha_fin"`
}
