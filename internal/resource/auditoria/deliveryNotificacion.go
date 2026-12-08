package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/auditoria"
)

type DeliveryNotificacionResource struct {
	ID                int       `json:"delivery_notificacion_id"`
	Canal             string    `json:"canal"`
	Error             string    `json:"error"`
	NotificacionId    int       `json:"notificacion_id"`
	PersonaId         int       `json:"persona_id"`
	EnviadoEn         time.Time `json:"enviado_en"`
	Destinatario      string    `json:"destinatario"`
	ProviderMessageId string    `json:"provider_message_id"`
	ComunidadId       int       `json:"comunidad_id"`
}

func NewDeliveryNotificacionResource(deliveryNotificacion model.DeliveryNotificacion) DeliveryNotificacionResource {
	return DeliveryNotificacionResource{
		ID:                deliveryNotificacion.DeliveryNotificacionId,
		Canal:             deliveryNotificacion.Canal,
		Error:             deliveryNotificacion.Error,
		NotificacionId:    deliveryNotificacion.NotificacionId,
		PersonaId:         deliveryNotificacion.PersonaId,
		EnviadoEn:         deliveryNotificacion.EnviadoEn,
		Destinatario:      deliveryNotificacion.Destinatario,
		ProviderMessageId: deliveryNotificacion.ProviderMessageId,
		ComunidadId:       deliveryNotificacion.ComunidadId,
	}
}
