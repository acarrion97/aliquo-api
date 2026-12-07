package model

import (
	"time"

	basemodel "github.com/acarrion97/aliquo-api/internal/model"
)

// CredencialQr: credencial opaca asociada a una invitacion, con hash,
// vigencia y control de usos (Documento Maestro v2.3, seccion 10.4).
type CredencialQr struct {
	CredencialQrId int `json:"credencial_qr_id"`
	basemodel.Base
	TokenHash       string     `json:"token_hash"`
	FechaExpiracion time.Time  `json:"fecha_expiracion"`
	UsosConsumidos  int        `json:"usos_consumidos"`
	LimiteUsos      int        `json:"limite_usos"`
	InvitacionId    int        `json:"invitacion_id"`
	RevocadoEn      *time.Time `json:"revocado_en"`
	ComunidadId     int        `json:"comunidad_id"`
}
