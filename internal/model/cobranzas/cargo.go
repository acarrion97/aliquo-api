package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// Cargo: obligacion emitida con importe historico, vencimiento y
// responsable (Documento Maestro v2.3, seccion 10.3).
type Cargo struct {
	CargoId int `json:"cargo_id"`
	basemodel.Base
	Periodo              time.Time `json:"periodo"`
	Monto                float64   `json:"monto"`
	FechaVencimiento     time.Time `json:"fecha_vencimiento"`
	TarifaId             *int      `json:"tarifa_id"`
	UnidadId             int       `json:"unidad_id"`
	Tipo                 string    `json:"tipo"`
	FechaEmision         time.Time `json:"fecha_emision"`
	ComunidadId          int       `json:"comunidad_id"`
	EmisionPeriodoId     *int      `json:"emision_periodo_id"`
	ClaveIdempotencia    string    `json:"clave_idempotencia"`
	ResponsablePersonaId *int      `json:"responsable_persona_id"`
	ConceptoId           int       `json:"concepto_id"`
}
