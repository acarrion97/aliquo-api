package resource

import model "github.com/acarrion97/aliquo-api/internal/model/suscripcionesSas"

type CaracteristicaPlanResource struct {
	ID                int    `json:"caracteristica_plan_id"`
	Habilitado        bool   `json:"habilitado"`
	PlanSuscripcionId int    `json:"plan_suscripcion_id"`
	Estado            string `json:"estado"`
	CaracteristicaId  int    `json:"caracteristica_id"`
}

func NewCaracteristicaPlanResource(caracteristicaPlan model.CaracteristicaPlan) CaracteristicaPlanResource {
	return CaracteristicaPlanResource{
		ID:                caracteristicaPlan.CaracteristicaPlanId,
		Habilitado:        caracteristicaPlan.Habilitado,
		PlanSuscripcionId: caracteristicaPlan.PlanSuscripcionId,
		Estado:            caracteristicaPlan.Estado,
		CaracteristicaId:  caracteristicaPlan.CaracteristicaId,
	}
}
