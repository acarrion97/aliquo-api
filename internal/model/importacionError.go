package model

type ImportacionError struct {
	ImportacionErrordId int `json:"importacionerrord_id"`
	Base
	Fila          string `json:"fila"`
	Campo         string `json:"campo"`
	Codigo        string `json:codigo`
	Mensaje       string `json:"mensaje"`
	ImportacionID string `json:"importacion_id"`
}
