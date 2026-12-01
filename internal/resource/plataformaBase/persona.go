package resource

import "github.com/acarrion97/aliquo-api/internal/model/plataformaBase"

type PersonaResource struct {
	ID                   int             `json:"persona_id"`
	Nombres              string          `json:"nombres"`
	Apellidos            string          `json:"apellidos"`
	Genero               string          `json:"genero"`
	TipoIdentificacion   string          `json:"tipo_identificacion"`
	NumeroIdentificacion string          `json:"numero_identificacion"`
	Email                string          `json:"email"`
	EmpresaID            string          `json:"empresa_id"`
	Telefono             string          `json:"telefono"`
	Empresa              EmpresaResource `json:"empresa"`
}

func NewPersonaResource(persona model.Persona, empresa model.Empresa) PersonaResource {
	return PersonaResource{
		ID:                   persona.PersonaId,
		Nombres:              persona.Nombres,
		Apellidos:            persona.Apellidos,
		Genero:               persona.Genero,
		TipoIdentificacion:   persona.TipoIdentificacion,
		NumeroIdentificacion: persona.NumeroIdentificacion,
		Email:                persona.Email,
		EmpresaID:            persona.EmpresaID,
		Telefono:             persona.Telefono,
		Empresa: EmpresaResource{empresa.EmpresaId,
			empresa.NombreComercial,
			empresa.RazonSocial,
			empresa.Ruc},
	}
}
