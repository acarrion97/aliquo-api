package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

type CuentaReceptora struct {
	CuentaReceptoraId int `json:"cuenta_receptora_id"`
	basemodel.Base
	Banco                 string `json:"banco"`
	TipoCuenta            string `json:"tipo_cuenta"`
	NumeroCuenta          string `json:"numero_cuenta"`
	Titular               string `json:"titular"`
	IdentificacionTitular string `json:"identificacion_titular"`
	ComunidadId           int    `json:"comunidad_id"`
}
