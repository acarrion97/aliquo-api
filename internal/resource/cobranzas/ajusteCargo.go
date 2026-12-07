package resource

import model "github.com/acarrion97/aliquo-api/internal/model/cobranzas"

type AjusteCargoResource struct {
	ID          int     `json:"ajuste_cargo_id"`
	TipoAjuste  string  `json:"tipo_ajuste"`
	Monto       float64 `json:"monto"`
	Razon       string  `json:"razon"`
	CargoId     int     `json:"cargo_id"`
	CreadoPor   int     `json:"creado_por"`
	ComunidadId int     `json:"comunidad_id"`
	Estado      string  `json:"estado"`
}

func NewAjusteCargoResource(ajuste model.AjusteCargo) AjusteCargoResource {
	return AjusteCargoResource{
		ID:          ajuste.AjusteCargoId,
		TipoAjuste:  ajuste.TipoAjuste,
		Monto:       ajuste.Monto,
		Razon:       ajuste.Razon,
		CargoId:     ajuste.CargoId,
		CreadoPor:   ajuste.CreadoPor,
		ComunidadId: ajuste.ComunidadId,
		Estado:      ajuste.Estado,
	}
}
