package resource

import "github.com/acarrion97/aliquo-api/internal/model/suscripcionesSas"

type PlanSuscripcionResource struct {
	ID                 int     `json:"plan_suscripcion_id"`
	Nombre             string  `json:"nombre"`
	Precio             float64 `json:"precio"`
	PeriodoPago        string  `json:"periodo_pago"`
	LimiteUnidad       int     `json:"limite_unidad"`
	LimiteGaritas      int     `json:"limite_garitas"`
	LimiteMensualDeQr  int     `json:"limite_mensual_de_qr"`
	LimiteNotificacion int     `json:"limite_notification"`
	Estado             string  `json:"estado"`
	Version            int     `json:"version"`
	CodigoPlan         string  `json:"codigo_plan"`
}

func NewPlanSuscripcionResource(plan model.PlanSuscripcion) PlanSuscripcionResource {
	return PlanSuscripcionResource{
		ID:                 plan.PlanSuscripcionId,
		Nombre:             plan.Nombre,
		Precio:             plan.Precio,
		PeriodoPago:        plan.PeriodoPago,
		LimiteUnidad:       plan.LimiteUnidad,
		LimiteGaritas:      plan.LimiteGaritas,
		LimiteMensualDeQr:  plan.LimiteMensualDeQr,
		LimiteNotificacion: plan.LimiteNotificacion,
		Estado:             plan.Estado,
		Version:            plan.Version,
		CodigoPlan:         plan.CodigoPlan,
	}
}
