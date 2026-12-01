package resource

import "github.com/acarrion97/aliquo-api/internal/model/plataformaBase"

type EmpresaResource struct {
	ID              int    `json:"empresa_id"`
	NombreComercial string `json:"nombre_comercial"`
	RazonSocial     string `json:"razon_social"`
	Ruc             string `json:"ruc"`
}

func NewEmpresaResource(empresa model.Empresa) EmpresaResource {
	return EmpresaResource{
		ID:              empresa.EmpresaId,
		NombreComercial: empresa.NombreComercial,
		RazonSocial:     empresa.RazonSocial,
		Ruc:             empresa.Ruc,
	}
}
