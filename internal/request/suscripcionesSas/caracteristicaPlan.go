package request

import (
	"errors"
	"strings"
)

type CaracteristicaPlanInsertRequest struct {
	ID                int    `json:"caracteristica_plan_id"`
	Habilitado        bool   `json:"habilitado"`
	PlanSuscripcionId int    `json:"plan_suscripcion_id"`
	Estado            string `json:"estado"`
	CaracteristicaId  int    `json:"caracteristica_id"`
}

func (r CaracteristicaPlanInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateCaracteristicaPlanFields(r.PlanSuscripcionId, r.Estado, r.CaracteristicaId)
}

type CaracteristicaPlanUpdateRequest struct {
	Habilitado        bool   `json:"habilitado"`
	PlanSuscripcionId int    `json:"plan_suscripcion_id"`
	Estado            string `json:"estado"`
	CaracteristicaId  int    `json:"caracteristica_id"`
}

func (r CaracteristicaPlanUpdateRequest) Validate() error {
	return validateCaracteristicaPlanFields(r.PlanSuscripcionId, r.Estado, r.CaracteristicaId)
}

func validateCaracteristicaPlanFields(planSuscripcionId int, estado string, caracteristicaId int) error {
	if planSuscripcionId <= 0 {
		return errors.New("plan_suscripcion_id is required")
	}
	if strings.TrimSpace(estado) == "" {
		return errors.New("estado is required")
	}
	if caracteristicaId <= 0 {
		return errors.New("caracteristica_id is required")
	}
	return nil
}
