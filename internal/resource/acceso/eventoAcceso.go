package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/acceso"
)

type EventoAccesoResource struct {
	ID                  int       `json:"evento_acceso_id"`
	TipoEvento          string    `json:"tipo_evento"`
	Resultado           string    `json:"resultado"`
	Razon               *string   `json:"razon"`
	FechaOurrencia      time.Time `json:"fecha_ocurrencia"`
	InvitacionId        *int      `json:"invitacion_id"`
	PuntoAccesoId       int       `json:"punto_acceso_id"`
	GuardiaUsuarioId    int       `json:"guardia_usuario_id"`
	DispositivoAccesoId int       `json:"dispositivo_acceso_id"`
	ComunidadId         int       `json:"comunidad_id"`
	CredencialQrId      *int      `json:"credencial_qr_id"`
	EventoOrigenId      *int      `json:"evento_origen_id"`
	SesionDispositivoId int       `json:"sesion_dispositivo_id"`
	FechaCreacion       time.Time `json:"fecha_creacion"`
	UnidadId            *int      `json:"unidad_id"`
	ClaveIdempotencia   string    `json:"clave_idempotencia"`
	IdentidadVerificada *bool     `json:"identidad_verificada"`
}

func NewEventoAccesoResource(evento model.EventoAcceso) EventoAccesoResource {
	return EventoAccesoResource{
		ID:                  evento.EventoAccesoId,
		TipoEvento:          evento.TipoEvento,
		Resultado:           evento.Resultado,
		Razon:               evento.Razon,
		FechaOurrencia:      evento.FechaOurrencia,
		InvitacionId:        evento.InvitacionId,
		PuntoAccesoId:       evento.PuntoAccesoId,
		GuardiaUsuarioId:    evento.GuardiaUsuarioId,
		DispositivoAccesoId: evento.DispositivoAccesoId,
		ComunidadId:         evento.ComunidadId,
		CredencialQrId:      evento.CredencialQrId,
		EventoOrigenId:      evento.EventoOrigenId,
		SesionDispositivoId: evento.SesionDispositivoId,
		FechaCreacion:       evento.FechaCreacion,
		UnidadId:            evento.UnidadId,
		ClaveIdempotencia:   evento.ClaveIdempotencia,
		IdentidadVerificada: evento.IdentidadVerificada,
	}
}
