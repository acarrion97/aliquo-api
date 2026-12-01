package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

type ImportacionError struct {
	ImportacionErrordId int `json:"importacion_error_id"`
	basemodel.Base
	Fila          string `json:"fila"`
	Campo         string `json:"campo"`
	Codigo        string `json:"codigo"`
	Mensaje       string `json:"mensaje"`
	ImportacionID string `json:"importacion_id"`
}
