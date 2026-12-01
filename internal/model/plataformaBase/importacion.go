package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

type Importacion struct {
	ImportacionId int `json:"importacion_id"`
	basemodel.Base
	Tipo        string `json:"tipo"`
	AdjuntoId   int    `json:"adjunto_id"`
	FilasTotal  int    `json:"filas_total"`
	FilasOk     int    `json:"filas_ok"`
	FilasError  int    `json:"filas_error"`
	ComunidadId string `json:"comunidad_id"`
}
