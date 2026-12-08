package resource

import (
	"encoding/json"
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/auditoria"
)

type AuditoriaEventoResource struct {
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

func NewAuditoriaEventoResource(auditoriaEvento model.AuditoriaEvento) AuditoriaEventoResource {
	return AuditoriaEventoResource{
		ID:             auditoriaEvento.AuditoriaEventoId,
		ComunidadId:    auditoriaEvento.ComunidadId,
		ActorId:        auditoriaEvento.ActorId,
		EntidadId:      auditoriaEvento.EntidadId,
		Accion:         auditoriaEvento.Accion,
		Metadata:       auditoriaEvento.Metadata,
		EntidadTipo:    auditoriaEvento.EntidadTipo,
		Ip:             auditoriaEvento.Ip,
		FechaAuditoria: auditoriaEvento.FechaAuditoria,
	}
}
