package request

import (
	"encoding/json"
	"errors"
	"strings"
	"time"
)

type AuditoriaEventoInsertRequest struct {
	ID             int             `json:"auditoria_evento_id"`
	ComunidadId    int             `json:"comunidad_id"`
	ActorId        int             `json:"actor_id"`
	EntidadId      string          `json:"entidad_id"`
	Accion         string          `json:"accion"`
	Metadata       json.RawMessage `json:"metadata"`
	EntidadTipo    string          `json:"entidad_tipo"`
	Ip             string          `json:"ip"`
	FechaAuditoria time.Time       `json:"fecha_auditoria"`
}

func (r AuditoriaEventoInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateAuditoriaEventoFields(r.ComunidadId, r.ActorId, r.EntidadId, r.Accion, r.Metadata, r.EntidadTipo, r.Ip, r.FechaAuditoria)
}

type AuditoriaEventoUpdateRequest struct {
	ComunidadId    int             `json:"comunidad_id"`
	ActorId        int             `json:"actor_id"`
	EntidadId      string          `json:"entidad_id"`
	Accion         string          `json:"accion"`
	Metadata       json.RawMessage `json:"metadata"`
	EntidadTipo    string          `json:"entidad_tipo"`
	Ip             string          `json:"ip"`
	FechaAuditoria time.Time       `json:"fecha_auditoria"`
}

func (r AuditoriaEventoUpdateRequest) Validate() error {
	return validateAuditoriaEventoFields(r.ComunidadId, r.ActorId, r.EntidadId, r.Accion, r.Metadata, r.EntidadTipo, r.Ip, r.FechaAuditoria)
}

func validateAuditoriaEventoFields(comunidadId int, actorId int, entidadId string, accion string, metadata json.RawMessage, entidadTipo string, ip string, fechaAuditoria time.Time) error {
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if actorId <= 0 {
		return errors.New("actor_id is required")
	}
	if strings.TrimSpace(entidadId) == "" {
		return errors.New("entidad_id is required")
	}
	if strings.TrimSpace(accion) == "" {
		return errors.New("accion is required")
	}
	if len(metadata) == 0 {
		return errors.New("metadata is required")
	}
	if strings.TrimSpace(entidadTipo) == "" {
		return errors.New("entidad_tipo is required")
	}
	if strings.TrimSpace(ip) == "" {
		return errors.New("ip is required")
	}
	if fechaAuditoria.IsZero() {
		return errors.New("fecha_auditoria is required")
	}
	return nil
}
