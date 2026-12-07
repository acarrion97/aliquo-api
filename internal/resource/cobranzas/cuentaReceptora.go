package resource

import model "github.com/acarrion97/aliquo-api/internal/model/cobranzas"

type CuentaReceptoraResource struct {
	ID                    int    `json:"cuenta_receptora_id"`
	Banco                 string `json:"banco"`
	TipoCuenta            string `json:"tipo_cuenta"`
	NumeroCuenta          string `json:"numero_cuenta"`
	Titular               string `json:"titular"`
	IdentificacionTitular string `json:"identificacion_titular"`
	ComunidadId           int    `json:"comunidad_id"`
	Estado                string `json:"estado"`
}

func NewCuentaReceptoraResource(cuenta model.CuentaReceptora) CuentaReceptoraResource {
	return CuentaReceptoraResource{
		ID:                    cuenta.CuentaReceptoraId,
		Banco:                 cuenta.Banco,
		TipoCuenta:            cuenta.TipoCuenta,
		NumeroCuenta:          cuenta.NumeroCuenta,
		Titular:               cuenta.Titular,
		IdentificacionTitular: cuenta.IdentificacionTitular,
		ComunidadId:           cuenta.ComunidadId,
		Estado:                cuenta.Estado,
	}
}
