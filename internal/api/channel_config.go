package api

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

type channelCredentials map[string]string

type channelConfigRequest struct {
	CommunityID int64              `json:"comunidad_id"`
	Credentials channelCredentials `json:"credenciales"`
}

type channelTestRequest struct {
	CommunityID int64  `json:"comunidad_id"`
	Recipient   string `json:"destinatario"`
}

var channelFields = map[string][]string{
	"correo":          {"api_key", "remitente"},
	"sms":             {"account_sid", "auth_token", "remitente"},
	"whatsapp":        {"access_token", "phone_number_id"},
	"google-calendar": {"client_id", "client_secret", "refresh_token", "calendar_id"},
}

var channelRequiredFields = map[string][]string{
	"correo": {"api_key", "remitente"}, "sms": {"account_sid", "auth_token", "remitente"},
	"whatsapp": {"access_token", "phone_number_id"}, "google-calendar": {"client_id", "client_secret"},
}

func (h *handlers) getChannelConfig(c *gin.Context) {
	communityID, ac, ok := h.authorizeChannelConfig(c)
	if !ok {
		return
	}
	channel := c.Param("canal")
	if _, valid := channelFields[channel]; !valid {
		writeError(c, http.StatusBadRequest, "invalid_channel", "unsupported notification channel")
		return
	}
	var ciphertext []byte
	var updated time.Time
	err := h.db.QueryRowContext(c.Request.Context(), `
		SELECT credenciales_cifradas, fecha_modificacion
		FROM configuraciones_canales_notificacion WHERE comunidad_id=$1 AND canal=$2`, communityID, channel,
	).Scan(&ciphertext, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		data := map[string]any{"configurado": false, "campos": channelFields[channel]}
		if channel == "google-calendar" {
			data["redirect_uri"] = os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")
		}
		writeJSON(c, http.StatusOK, map[string]any{"data": data})
		return
	}
	if err != nil {
		h.fail(c, "read channel config", err)
		return
	}
	credentials, err := decryptChannelCredentials(ciphertext)
	if err != nil {
		h.fail(c, "decrypt channel config", err)
		return
	}
	data := map[string]any{"configurado": true, "conectado": channel != "google-calendar" || credentials["refresh_token"] != "", "campos": channelFields[channel], "fecha_modificacion": updated}
	if channel == "google-calendar" {
		data["redirect_uri"] = os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")
	}
	writeJSON(c, http.StatusOK, map[string]any{"data": data})
	_ = ac
}

func (h *handlers) saveChannelConfig(c *gin.Context) {
	communityID, ac, ok := h.authorizeChannelConfig(c)
	if !ok {
		return
	}
	channel := c.Param("canal")
	fields, valid := channelFields[channel]
	if !valid {
		writeError(c, http.StatusBadRequest, "invalid_channel", "unsupported notification channel")
		return
	}
	var req channelConfigRequest
	if err := decodeJSON(c, &req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid channel configuration")
		return
	}
	if req.CommunityID != communityID {
		writeError(c, http.StatusForbidden, "forbidden", "community mismatch")
		return
	}
	for key, value := range req.Credentials {
		if !containsString(fields, key) || strings.ContainsRune(value, '\x00') {
			writeError(c, http.StatusBadRequest, "invalid_credentials", "unsupported credential field")
			return
		}
	}
	previous := channelCredentials{}
	var ciphertext []byte
	err := h.db.QueryRowContext(c.Request.Context(), "SELECT credenciales_cifradas FROM configuraciones_canales_notificacion WHERE comunidad_id=$1 AND canal=$2", communityID, channel).Scan(&ciphertext)
	if err == nil {
		previous, err = decryptChannelCredentials(ciphertext)
		if err != nil {
			h.fail(c, "decrypt existing channel config", err)
			return
		}
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		h.fail(c, "read existing channel config", err)
		return
	}
	for _, key := range channelRequiredFields[channel] {
		if value := strings.TrimSpace(req.Credentials[key]); value != "" {
			previous[key] = value
		}
		if previous[key] == "" {
			writeError(c, http.StatusUnprocessableEntity, "missing_credential", "all required credentials must be provided")
			return
		}
	}
	encoded, err := json.Marshal(previous)
	if err != nil {
		h.fail(c, "encode channel config", err)
		return
	}
	ciphertext, err = encryptChannelCredentials(encoded)
	if err != nil {
		h.fail(c, "encrypt channel config", err)
		return
	}
	_, err = h.db.ExecContext(c.Request.Context(), `
		INSERT INTO configuraciones_canales_notificacion (comunidad_id, canal, credenciales_cifradas, actualizado_por)
		VALUES ($1,$2,$3,$4) ON CONFLICT (comunidad_id, canal) DO UPDATE
		SET credenciales_cifradas=EXCLUDED.credenciales_cifradas, actualizado_por=EXCLUDED.actualizado_por, fecha_modificacion=now()`,
		communityID, channel, ciphertext, ac.actorID)
	if err != nil {
		h.fail(c, "save channel config", err)
		return
	}
	writeJSON(c, http.StatusOK, map[string]any{"data": map[string]any{"configurado": true, "conectado": channel != "google-calendar" || previous["refresh_token"] != ""}})
}

func (h *handlers) testChannelConfig(c *gin.Context) {
	communityID, _, ok := h.authorizeChannelConfig(c)
	if !ok {
		return
	}
	channel := c.Param("canal")
	if _, valid := channelFields[channel]; !valid {
		writeError(c, http.StatusBadRequest, "invalid_channel", "unsupported notification channel")
		return
	}
	var req channelTestRequest
	if err := decodeJSON(c, &req); err != nil || req.CommunityID != communityID || (channel != "google-calendar" && strings.TrimSpace(req.Recipient) == "") {
		writeError(c, http.StatusBadRequest, "invalid_request", "community and test recipient are required")
		return
	}
	var ciphertext []byte
	if err := h.db.QueryRowContext(c.Request.Context(), "SELECT credenciales_cifradas FROM configuraciones_canales_notificacion WHERE comunidad_id=$1 AND canal=$2", communityID, channel).Scan(&ciphertext); err != nil {
		writeError(c, http.StatusConflict, "not_configured", "save provider credentials before sending a test")
		return
	}
	credentials, err := decryptChannelCredentials(ciphertext)
	if err != nil {
		h.fail(c, "decrypt channel config for test", err)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	messageID, err := sendChannelTest(ctx, channel, credentials, req.Recipient)
	if err != nil {
		writeError(c, http.StatusBadGateway, "provider_error", safeProviderError(err))
		return
	}
	writeJSON(c, http.StatusOK, map[string]any{"data": map[string]any{"enviado": true, "provider_message_id": messageID}})
}

func (h *handlers) authorizeChannelConfig(c *gin.Context) (int64, *accessContext, bool) {
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return 0, nil, false
	}
	if disabled, _ := c.Get("auth.disabled"); disabled == true {
		writeError(c, http.StatusServiceUnavailable, "auth_required", "channel credentials require authenticated API access")
		return 0, nil, false
	}
	communityID, err := parsePositiveID(c.Query("comunidad_id"))
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "valid comunidad_id query parameter is required")
		return 0, nil, false
	}
	ac, ok := h.accessFor(c)
	if !ok {
		return 0, nil, false
	}
	if !ac.isAdminIn(communityID) {
		writeError(c, http.StatusForbidden, "forbidden", "only an administrator of this community can manage channel credentials")
		return 0, nil, false
	}
	return communityID, ac, true
}

func encryptChannelCredentials(plaintext []byte) ([]byte, error) {
	key, err := channelEncryptionKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return append(nonce, gcm.Seal(nil, nonce, plaintext, []byte("aliquo-notification-channel-v1"))...), nil
}

func decryptChannelCredentials(data []byte) (channelCredentials, error) {
	key, err := channelEncryptionKey()
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(data) < gcm.NonceSize() {
		return nil, errors.New("invalid encrypted channel configuration")
	}
	plain, err := gcm.Open(nil, data[:gcm.NonceSize()], data[gcm.NonceSize():], []byte("aliquo-notification-channel-v1"))
	if err != nil {
		return nil, errors.New("channel credential decryption failed")
	}
	var credentials channelCredentials
	if err := json.Unmarshal(plain, &credentials); err != nil {
		return nil, err
	}
	return credentials, nil
}

func channelEncryptionKey() ([]byte, error) {
	value := strings.TrimSpace(os.Getenv("NOTIFICATION_CONFIG_KEY"))
	if value == "" {
		return nil, errors.New("NOTIFICATION_CONFIG_KEY is required")
	}
	key, err := base64.StdEncoding.DecodeString(value)
	if err != nil || len(key) != 32 {
		return nil, errors.New("NOTIFICATION_CONFIG_KEY must be base64 encoded 32 bytes")
	}
	return key, nil
}

func sendChannelTest(ctx context.Context, channel string, credentials channelCredentials, recipient string) (string, error) {
	client := &http.Client{Timeout: 12 * time.Second}
	switch channel {
	case "correo":
		body, _ := json.Marshal(map[string]any{"from": credentials["remitente"], "to": []string{recipient}, "subject": "Prueba de notificaciones ALIQUO", "text": "La conexión de correo de esta comunidad está funcionando."})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.resend.com/emails", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+credentials["api_key"])
		req.Header.Set("Content-Type", "application/json")
		return providerRequest(client, req)
	case "sms", "whatsapp":
		var endpoint, to, from, auth string
		form := url.Values{}
		if channel == "sms" {
			sid := credentials["account_sid"]
			endpoint = "https://api.twilio.com/2010-04-01/Accounts/" + url.PathEscape(sid) + "/Messages.json"
			to, from, auth = recipient, credentials["remitente"], sid+":"+credentials["auth_token"]
		} else {
			phoneID := credentials["phone_number_id"]
			endpoint = "https://graph.facebook.com/v22.0/" + url.PathEscape(phoneID) + "/messages"
			to, from = recipient, credentials["phone_number_id"]
			body, _ := json.Marshal(map[string]any{"messaging_product": "whatsapp", "to": to, "type": "text", "text": map[string]string{"body": "Prueba de notificaciones ALIQUO: WhatsApp conectado."}})
			req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
			req.Header.Set("Authorization", "Bearer "+credentials["access_token"])
			req.Header.Set("Content-Type", "application/json")
			return providerRequest(client, req)
		}
		form.Set("To", to)
		form.Set("From", from)
		form.Set("Body", "Prueba de notificaciones ALIQUO: canal conectado.")
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
		req.SetBasicAuth(strings.Split(auth, ":")[0], strings.SplitN(auth, ":", 2)[1])
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		return providerRequest(client, req)
	case "google-calendar":
		accessToken, err := googleAccessToken(ctx, credentials)
		if err != nil {
			return "", err
		}
		calendarID := credentials["calendar_id"]
		if calendarID == "" {
			calendarID = "primary"
		}
		start := time.Now().Add(15 * time.Minute).UTC()
		end := start.Add(30 * time.Minute)
		body, _ := json.Marshal(map[string]any{"summary": "Prueba de notificaciones ALIQUO", "description": "Evento creado para verificar la integración de ALIQUO.", "start": map[string]string{"dateTime": start.Format(time.RFC3339)}, "end": map[string]string{"dateTime": end.Format(time.RFC3339)}})
		req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://www.googleapis.com/calendar/v3/calendars/"+url.PathEscape(calendarID)+"/events", bytes.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+accessToken)
		req.Header.Set("Content-Type", "application/json")
		return providerRequest(client, req)
	default:
		return "", fmt.Errorf("unsupported channel")
	}
}

type googleOAuthState struct {
	CommunityID int64  `json:"c"`
	IssuedAt    int64  `json:"t"`
	Nonce       string `json:"n"`
}

func (h *handlers) startGoogleOAuth(c *gin.Context) {
	communityID, _, ok := h.authorizeChannelConfig(c)
	if !ok {
		return
	}
	var req struct {
		CommunityID int64 `json:"comunidad_id"`
	}
	if err := decodeJSON(c, &req); err != nil || req.CommunityID != communityID {
		writeError(c, http.StatusBadRequest, "invalid_request", "community mismatch")
		return
	}
	redirectURI := strings.TrimSpace(os.Getenv("GOOGLE_OAUTH_REDIRECT_URL"))
	if redirectURI == "" {
		writeError(c, http.StatusServiceUnavailable, "google_oauth_unconfigured", "configure GOOGLE_OAUTH_REDIRECT_URL on the API first")
		return
	}
	var encrypted []byte
	if err := h.db.QueryRowContext(c.Request.Context(), "SELECT credenciales_cifradas FROM configuraciones_canales_notificacion WHERE comunidad_id=$1 AND canal='google-calendar'", communityID).Scan(&encrypted); err != nil {
		writeError(c, http.StatusConflict, "not_configured", "save Google OAuth client credentials first")
		return
	}
	credentials, err := decryptChannelCredentials(encrypted)
	if err != nil {
		h.fail(c, "decrypt Google credentials", err)
		return
	}
	if credentials["client_id"] == "" || credentials["client_secret"] == "" {
		writeError(c, http.StatusConflict, "not_configured", "save Google OAuth client credentials first")
		return
	}
	state, err := signGoogleState(googleOAuthState{CommunityID: communityID, IssuedAt: time.Now().Unix(), Nonce: randomStateNonce()})
	if err != nil {
		h.fail(c, "sign Google OAuth state", err)
		return
	}
	params := url.Values{"client_id": {credentials["client_id"]}, "redirect_uri": {redirectURI}, "response_type": {"code"}, "scope": {"https://www.googleapis.com/auth/calendar.events"}, "access_type": {"offline"}, "prompt": {"consent"}, "state": {state}}
	writeJSON(c, http.StatusOK, map[string]any{"data": map[string]string{"url": "https://accounts.google.com/o/oauth2/v2/auth?" + params.Encode()}})
}

func (h *handlers) googleOAuthCallback(c *gin.Context) {
	frontend := strings.TrimRight(strings.TrimSpace(os.Getenv("FRONTEND_URL")), "/")
	if frontend == "" {
		frontend = "http://localhost:3000"
	}
	redirect := frontend + "/dashboard/configuracion-canales?google=error"
	if c.Query("error") != "" {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	state, err := verifyGoogleState(c.Query("state"))
	if err != nil || time.Since(time.Unix(state.IssuedAt, 0)) > 10*time.Minute || time.Until(time.Unix(state.IssuedAt, 0)) > time.Minute || state.CommunityID <= 0 || state.Nonce == "" {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	var encrypted []byte
	if err := h.db.QueryRowContext(c.Request.Context(), "SELECT credenciales_cifradas FROM configuraciones_canales_notificacion WHERE comunidad_id=$1 AND canal='google-calendar'", state.CommunityID).Scan(&encrypted); err != nil {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	credentials, err := decryptChannelCredentials(encrypted)
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 12*time.Second)
	defer cancel()
	form := url.Values{"code": {c.Query("code")}, "client_id": {credentials["client_id"]}, "client_secret": {credentials["client_secret"]}, "redirect_uri": {os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")}, "grant_type": {"authorization_code"}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := (&http.Client{Timeout: 12 * time.Second}).Do(req)
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	defer res.Body.Close()
	var tokenResponse struct {
		RefreshToken string `json:"refresh_token"`
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&tokenResponse) != nil || tokenResponse.RefreshToken == "" {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	credentials["refresh_token"] = tokenResponse.RefreshToken
	plain, err := json.Marshal(credentials)
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	updated, err := encryptChannelCredentials(plain)
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	_, err = h.db.ExecContext(ctx, "UPDATE configuraciones_canales_notificacion SET credenciales_cifradas=$1, fecha_modificacion=now() WHERE comunidad_id=$2 AND canal='google-calendar'", updated, state.CommunityID)
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	c.Redirect(http.StatusSeeOther, frontend+"/dashboard/configuracion-canales?google=connected")
}

func googleAccessToken(ctx context.Context, credentials channelCredentials) (string, error) {
	form := url.Values{"client_id": {credentials["client_id"]}, "client_secret": {credentials["client_secret"]}, "refresh_token": {credentials["refresh_token"]}, "grant_type": {"refresh_token"}}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := (&http.Client{Timeout: 12 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	var result struct {
		AccessToken string `json:"access_token"`
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&result) != nil || result.AccessToken == "" {
		return "", errors.New("Google authorization failed")
	}
	return result.AccessToken, nil
}

func signGoogleState(state googleOAuthState) (string, error) {
	plain, err := json.Marshal(state)
	if err != nil {
		return "", err
	}
	key, err := channelEncryptionKey()
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(plain)
	return base64.RawURLEncoding.EncodeToString(plain) + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}

func verifyGoogleState(value string) (googleOAuthState, error) {
	parts := strings.Split(value, ".")
	if len(parts) != 2 {
		return googleOAuthState{}, errors.New("invalid state")
	}
	plain, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return googleOAuthState{}, err
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return googleOAuthState{}, err
	}
	key, err := channelEncryptionKey()
	if err != nil {
		return googleOAuthState{}, err
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write(plain)
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return googleOAuthState{}, errors.New("invalid signature")
	}
	var state googleOAuthState
	err = json.Unmarshal(plain, &state)
	return state, err
}

func randomStateNonce() string {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 36)
	}
	return base64.RawURLEncoding.EncodeToString(raw)
}

func providerRequest(client *http.Client, req *http.Request) (string, error) {
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return "", fmt.Errorf("provider returned HTTP %d", res.StatusCode)
	}
	var parsed map[string]any
	_ = json.Unmarshal(body, &parsed)
	for _, key := range []string{"id", "sid"} {
		if value, ok := parsed[key].(string); ok {
			return value, nil
		}
	}
	return "accepted", nil
}

func safeProviderError(err error) string {
	if err == nil {
		return "provider request failed"
	}
	return "No se pudo enviar la prueba. Revisa las credenciales y el destinatario en el proveedor."
}

func parsePositiveID(value string) (int64, error) {
	var id int64
	_, err := fmt.Sscan(value, &id)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid id")
	}
	return id, nil
}
