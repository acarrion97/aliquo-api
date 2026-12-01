package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

type Empresa struct {
	EmpresaId int `json:"empresa_id"`
	basemodel.Base
	RazonSocial     string `json:"razon_social"`
	NombreComercial string `json:"nombre_comercial"`
	Ruc             string `json:"ruc"`
}
