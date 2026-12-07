package resource

import (
	"time"

	model "github.com/acarrion97/aliquo-api/internal/model/acceso"
)

type CredencialQrResource struct {
	ID              int        `json:"credencial_qr_id"`
	TokenHash       string     `json:"token_hash"`
	FechaExpiracion time.Time  `json:"fecha_expiracion"`
	UsosConsumidos  int        `json:"usos_consumidos"`
	LimiteUsos      int        `json:"limite_usos"`
	InvitacionId    int        `json:"invitacion_id"`
	RevocadoEn      *time.Time `json:"revocado_en"`
	ComunidadId     int        `json:"comunidad_id"`
	Estado          string     `json:"estado"`
}

func NewCredencialQrResource(credencial model.CredencialQr) CredencialQrResource {
	return CredencialQrResource{
		ID:              credencial.CredencialQrId,
		TokenHash:       credencial.TokenHash,
		FechaExpiracion: credencial.FechaExpiracion,
		UsosConsumidos:  credencial.UsosConsumidos,
		LimiteUsos:      credencial.LimiteUsos,
		InvitacionId:    credencial.InvitacionId,
		RevocadoEn:      credencial.RevocadoEn,
		ComunidadId:     credencial.ComunidadId,
		Estado:          credencial.Estado,
	}
}
