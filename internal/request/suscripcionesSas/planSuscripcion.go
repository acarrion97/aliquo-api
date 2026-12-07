package request

import (
	"errors"
	"strings"
)

type PlanSuscripcionInsertRequest struct {
	ID                 int     `json:"plan_suscripcion_id"`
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

func (r PlanSuscripcionInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validatePlanSuscripcionFields(r.Nombre, r.Precio, r.PeriodoPago, r.LimiteUnidad, r.LimiteGaritas, r.LimiteMensualDeQr, r.LimiteNotificacion, r.CodigoPlan)
}

type PlanSuscripcionUpdateRequest struct {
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

func (r PlanSuscripcionUpdateRequest) Validate() error {
	return validatePlanSuscripcionFields(r.Nombre, r.Precio, r.PeriodoPago, r.LimiteUnidad, r.LimiteGaritas, r.LimiteMensualDeQr, r.LimiteNotificacion, r.CodigoPlan)
}

func validatePlanSuscripcionFields(nombre string, precio float64, periodoPago string, limiteUnidad int, limiteGaritas int, limiteMensualDeQr int, limiteNotificacion int, codigoPlan string) error {
	if strings.TrimSpace(nombre) == "" {
		return errors.New("nombre is required")
	}
	if precio < 0 {
		return errors.New("precio must not be negative")
	}
	if strings.TrimSpace(periodoPago) == "" {
		return errors.New("periodo_pago is required")
	}
	if limiteUnidad < 0 {
		return errors.New("limite_unidad must not be negative")
	}
	if limiteGaritas < 0 {
		return errors.New("limite_garitas must not be negative")
	}
	if limiteMensualDeQr < 0 {
		return errors.New("limite_mensual_de_qr must not be negative")
	}
	if limiteNotificacion < 0 {
		return errors.New("limite_notification must not be negative")
	}
	if strings.TrimSpace(codigoPlan) == "" {
		return errors.New("codigo_plan is required")
	}
	return nil
}
