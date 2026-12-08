package model

import (
	"encoding/json"
	"time"
)

// AuditoriaEvento: bitacora transversal de acciones sobre entidades,
// actor y contexto (Documento Maestro v2.3, seccion 10.6).
type AuditoriaEvento struct {
	AuditoriaEventoId int             `json:"auditoria_evento_id"`
	ComunidadId       int             `json:"comunidad_id"`
	ActorId           int             `json:"actor_id"`
	EntidadId         string          `json:"entidad_id"`
	Accion            string          `json:"accion"`
	Metadata          json.RawMessage `json:"metadata"`
	EntidadTipo       string          `json:"entidad_tipo"`
	Ip                string          `json:"ip"`
	FechaAuditoria    time.Time       `json:"fecha_auditoria"`
}
