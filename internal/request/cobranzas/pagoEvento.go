package request

import (
	"errors"
	"strings"
)

type PagoEventoInsertRequest struct {
	ID             int     `json:"pago_evento_id"`
	PagoId         int     `json:"pago_id"`
	EstadoAnterior *string `json:"estado_anterior"`
	EstadoNuevo    string  `json:"estado_nuevo"`
	ActorId        int     `json:"actor_id"`
	Motivo         *string `json:"motivo"`
	ComunidadId    int     `json:"comunidad_id"`
}

func (r PagoEventoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validatePagoEventoFields(r.PagoId, r.EstadoNuevo, r.ActorId, r.ComunidadId)
}

type PagoEventoUpdateRequest struct {
	PagoId         int     `json:"pago_id"`
	EstadoAnterior *string `json:"estado_anterior"`
	EstadoNuevo    string  `json:"estado_nuevo"`
	ActorId        int     `json:"actor_id"`
	Motivo         *string `json:"motivo"`
	ComunidadId    int     `json:"comunidad_id"`
}

func (r PagoEventoUpdateRequest) Validate() error {
	return validatePagoEventoFields(r.PagoId, r.EstadoNuevo, r.ActorId, r.ComunidadId)
}

// validatePagoEventoFields: estado_anterior es nulo en la primera transicion
// y motivo es opcional (10.3).
func validatePagoEventoFields(pagoId int, estadoNuevo string, actorId int, comunidadId int) error {
	if pagoId <= 0 {
		return errors.New("pago_id is required")
	}
	if strings.TrimSpace(estadoNuevo) == "" {
		return errors.New("estado_nuevo is required")
	}
	if actorId <= 0 {
		return errors.New("actor_id is required")
	}
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	return nil
}
