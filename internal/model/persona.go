package model

type Persona struct {
	PersonaId int `json:"persona_id"`
	Base
	Nombres              string `json:"nombres"`
	Apellidos            string `json:"apellidos"`
	Genero               string `json:genero`
	TipoIdentificacion   string `json:"tipo_identificacion"`
	NumeroIdentificacion string `json:"numero_identificacion"`
	Email                string `json:"email"`
	EmpresaID            string `json:"empresa_id"`
	Telefono             string `json:"telefono"`
}
