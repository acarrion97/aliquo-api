package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/cobranzas"
)

type CargoResource struct {
	ID                   int       `json:"cargo_id"`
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
	Estado               string    `json:"estado"`
}

func NewCargoResource(cargo model.Cargo) CargoResource {
	return CargoResource{
		ID:                   cargo.CargoId,
		Periodo:              cargo.Periodo,
		Monto:                cargo.Monto,
		FechaVencimiento:     cargo.FechaVencimiento,
		TarifaId:             cargo.TarifaId,
		UnidadId:             cargo.UnidadId,
		Tipo:                 cargo.Tipo,
		FechaEmision:         cargo.FechaEmision,
		ComunidadId:          cargo.ComunidadId,
		EmisionPeriodoId:     cargo.EmisionPeriodoId,
		ClaveIdempotencia:    cargo.ClaveIdempotencia,
		ResponsablePersonaId: cargo.ResponsablePersonaId,
		ConceptoId:           cargo.ConceptoId,
		Estado:               cargo.Estado,
	}
}
