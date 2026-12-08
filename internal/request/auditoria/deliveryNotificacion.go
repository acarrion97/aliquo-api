package request

import (
	"errors"
	"strings"
	"time"
)

type DeliveryNotificacionInsertRequest struct {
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

func (r DeliveryNotificacionInsertRequest) Validate() error {
	if r.ID < 0 {
		return errors.New("id must not be negative")
	}
	return validateDeliveryNotificacionFields(r.ComunidadId, r.Canal, r.NotificacionId, r.PersonaId, r.EnviadoEn, r.Destinatario, r.ProviderMessageId)
}

type DeliveryNotificacionUpdateRequest struct {
	Canal             string    `json:"canal"`
	Error             string    `json:"error"`
	NotificacionId    int       `json:"notificacion_id"`
	PersonaId         int       `json:"persona_id"`
	EnviadoEn         time.Time `json:"enviado_en"`
	Destinatario      string    `json:"destinatario"`
	ProviderMessageId string    `json:"provider_message_id"`
	ComunidadId       int       `json:"comunidad_id"`
}

func (r DeliveryNotificacionUpdateRequest) Validate() error {
	return validateDeliveryNotificacionFields(r.ComunidadId, r.Canal, r.NotificacionId, r.PersonaId, r.EnviadoEn, r.Destinatario, r.ProviderMessageId)
}

func validateDeliveryNotificacionFields(comunidadId int, canal string, notificacionId int, personaId int, enviadoEn time.Time, destinatario string, providerMessageId string) error {
	// Nulos segun el diccionario v2.3 (10.6): enviado_en,
	// provider_message_id y error admiten nulos.
	_ = enviadoEn
	_ = providerMessageId
	if comunidadId <= 0 {
		return errors.New("comunidad_id is required")
	}
	if strings.TrimSpace(canal) == "" {
		return errors.New("canal is required")
	}
	if notificacionId <= 0 {
		return errors.New("notificacion_id is required")
	}
	if personaId <= 0 {
		return errors.New("persona_id is required")
	}
	if strings.TrimSpace(destinatario) == "" {
		return errors.New("destinatario is required")
	}
	return nil
}
