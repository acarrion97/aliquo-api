package model

import basemodel "github.com/acarrion97/aliquo-api/internal/model"

// CaracteristicaPlan: habilitacion de una caracteristica para una version de
// plan (Documento Maestro v2.3, seccion 10.2).
type CaracteristicaPlan struct {
	CaracteristicaPlanId int `json:"caracteristica_plan_id"`
	basemodel.Base
	Habilitado        bool `json:"habilitado"`
	PlanSuscripcionId int  `json:"plan_suscripcion_id"`
	CaracteristicaId  int  `json:"caracteristica_id"`
}
