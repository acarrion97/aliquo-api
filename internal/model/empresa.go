package model

type Empresa struct {
	EmpresaId int `json:"empresa_id"`
	Base
	RazonSocial     string `json:"razon_social"`
	NombreComercial string `json:"nombre_comercial"`
	Ruc             string `json:"ruc"`
}
