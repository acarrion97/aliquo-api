package model

type Importacion struct {
	ImportacionId int `json:"importacion_id"`
	Base
	Tipo        string `json:"tipo"`
	AdjuntoId   int    `json:"adjunto_id"`
	FilasTotal  int    `json:"filas_total"`
	FilasOk     int    `json:"filas_ok"`
	FilasError  int    `json:"filas_error"`
	ComunidadId string `json:"comunidad_id"`
}
