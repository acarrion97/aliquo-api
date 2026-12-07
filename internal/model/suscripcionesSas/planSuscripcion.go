package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

// PlanSuscripcion: oferta comercial versionada y limites fijos del plan
// (Documento Maestro v2.3, seccion 10.2).
type PlanSuscripcion struct {
	PlanSuscripcionId int `json:"plan_suscripcion_id"`
	basemodel.Base
	Nombre             string  `json:"nombre"`
	Precio             float64 `json:"precio"`
	PeriodoPago        string  `json:"periodo_pago"`
	LimiteUnidad       int     `json:"limite_unidad"`
	LimiteGaritas      int     `json:"limite_garitas"`
	LimiteMensualDeQr  int     `json:"limite_mensual_de_qr"`
	LimiteNotificacion int     `json:"limite_notification"`
	Version            int     `json:"version"`
	CodigoPlan         string  `json:"codigo_plan"`
}
