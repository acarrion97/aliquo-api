package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// DeliveryNotificacion: seguimiento individual de entregas por destinatario
// y canal (Documento Maestro v2.3, seccion 10.6).
type DeliveryNotificacion struct {
	DeliveryNotificacionId int `json:"delivery_notificacion_id"`
	basemodel.Base
	Canal             string    `json:"canal"`
	Error             string    `json:"error"`
	NotificacionId    int       `json:"notificacion_id"`
	PersonaId         int       `json:"persona_id"`
	EnviadoEn         time.Time `json:"enviado_en"`
	Destinatario      string    `json:"destinatario"`
	ProviderMessageId string    `json:"provider_message_id"`
	ComunidadId       int       `json:"comunidad_id"`
}
