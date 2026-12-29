package api

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const (
	googleCalendarChannel       = "google-calendar"
	googleCalendarScope         = "https://www.googleapis.com/auth/calendar.events"
	googleDefaultTokenURI       = "https://oauth2.googleapis.com/token"
	googleCalendarModeNone      = "none"
	googleCalendarModeService   = "service_account"
	googleCalendarModeOAuth     = "oauth"
	googleCalendarMaxIDLength   = 255
	googleCalendarDefaultCalID  = "primary"
	googleCalendarTestStartLead = 15 * time.Minute
	googleCalendarTestDuration  = 30 * time.Minute
)

type googleServiceAccount struct {
	ClientEmail string
	PrivateKey  *rsa.PrivateKey
	TokenURI    string
}

type googleOAuthEnvConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
}

type googleCalendarEnvConfig struct {
	Mode           string
	AvailableModes []string
	ServiceAccount *googleServiceAccount
	OAuth          *googleOAuthEnvConfig
	ConfigError    string
}

func (cfg googleCalendarEnvConfig) isConfigured() bool {
	return cfg.Mode == googleCalendarModeService || cfg.Mode == googleCalendarModeOAuth
}

type googleOAuthState struct {
	CompanyID   int64  `json:"e"`
	CommunityID int64  `json:"c"`
	IssuedAt    int64  `json:"t"`
	Nonce       string `json:"n"`
}

func loadGoogleCalendarEnvConfig() googleCalendarEnvConfig {
	cfg := googleCalendarEnvConfig{Mode: googleCalendarModeNone}
	requestedMode := strings.ToLower(strings.TrimSpace(os.Getenv("GOOGLE_CALENDAR_MODE")))
	rawSA := strings.TrimSpace(os.Getenv("GOOGLE_SERVICE_ACCOUNT_JSON"))
	clientID := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	clientSecret := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_SECRET"))
	redirectURI := strings.TrimSpace(os.Getenv("GOOGLE_OAUTH_REDIRECT_URL"))

	var saErr string
	if rawSA != "" {
		sa, err := parseGoogleServiceAccount(rawSA)
		if err != nil {
			saErr = err.Error()
		} else {
			cfg.ServiceAccount = sa
			cfg.AvailableModes = append(cfg.AvailableModes, googleCalendarModeService)
		}
	}

	if clientID != "" && clientSecret != "" && redirectURI != "" {
		cfg.OAuth = &googleOAuthEnvConfig{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURI:  redirectURI,
		}
		cfg.AvailableModes = append(cfg.AvailableModes, googleCalendarModeOAuth)
	}

	switch requestedMode {
	case "":
		if cfg.ServiceAccount != nil {
			cfg.Mode = googleCalendarModeService
		} else if cfg.OAuth != nil {
			cfg.Mode = googleCalendarModeOAuth
		} else if saErr != "" {
			cfg.ConfigError = saErr
		}
	case googleCalendarModeService:
		if cfg.ServiceAccount != nil {
			cfg.Mode = googleCalendarModeService
		} else if saErr != "" {
			cfg.ConfigError = saErr
		} else {
			cfg.ConfigError = "GOOGLE_SERVICE_ACCOUNT_JSON is required when GOOGLE_CALENDAR_MODE=service_account"
		}
	case googleCalendarModeOAuth:
		if cfg.OAuth != nil {
			cfg.Mode = googleCalendarModeOAuth
		} else {
			cfg.ConfigError = "GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, and GOOGLE_OAUTH_REDIRECT_URL are required when GOOGLE_CALENDAR_MODE=oauth"
		}
	default:
		cfg.ConfigError = "GOOGLE_CALENDAR_MODE must be 'service_account' or 'oauth'"
	}

	return cfg
}

func parseGoogleServiceAccount(raw string) (*googleServiceAccount, error) {
	payload := []byte(raw)
	if !strings.HasPrefix(raw, "{") {
		decoded, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			decoded, err = base64.RawStdEncoding.DecodeString(raw)
			if err != nil {
				return nil, errors.New("GOOGLE_SERVICE_ACCOUNT_JSON must be valid JSON or base64-encoded JSON")
			}
		}
		payload = decoded
	}

	var parsed struct {
		ClientEmail string `json:"client_email"`
		PrivateKey  string `json:"private_key"`
		TokenURI    string `json:"token_uri"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return nil, errors.New("GOOGLE_SERVICE_ACCOUNT_JSON contains invalid JSON")
	}
	email := strings.TrimSpace(parsed.ClientEmail)
	if email == "" || strings.TrimSpace(parsed.PrivateKey) == "" {
		return nil, errors.New("GOOGLE_SERVICE_ACCOUNT_JSON requires client_email and private_key")
	}
	keyPEM := strings.ReplaceAll(parsed.PrivateKey, `\n`, "\n")
	block, _ := pem.Decode([]byte(keyPEM))
	if block == nil {
		return nil, errors.New("GOOGLE_SERVICE_ACCOUNT_JSON contains an invalid private_key PEM")
	}
	var rsaKey *rsa.PrivateKey
	if k, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		var ok bool
		rsaKey, ok = k.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("GOOGLE_SERVICE_ACCOUNT_JSON private_key must be an RSA key")
		}
	} else if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		rsaKey = k
	} else {
		return nil, errors.New("GOOGLE_SERVICE_ACCOUNT_JSON private_key could not be parsed")
	}

	tokenURI := strings.TrimSpace(parsed.TokenURI)
	if tokenURI == "" {
		tokenURI = googleDefaultTokenURI
	}
	return &googleServiceAccount{
		ClientEmail: email,
		PrivateKey:  rsaKey,
		TokenURI:    tokenURI,
	}, nil
}

func (h *handlers) resolveCompanyID(ctx context.Context, communityID int64) (int64, error) {
	var companyID int64
	err := h.db.QueryRowContext(ctx, "SELECT empresa_id FROM comunidades WHERE comunidad_id=$1", communityID).Scan(&companyID)
	return companyID, err
}

func (h *handlers) getGoogleCalendarConfig(c *gin.Context, communityID int64) {
	companyID, err := h.resolveCompanyID(c.Request.Context(), communityID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(c, http.StatusNotFound, "not_found", "community not found")
			return
		}
		h.fail(c, "resolve company for google calendar", err)
		return
	}
	envCfg := loadGoogleCalendarEnvConfig()
	data := buildGoogleCalendarResponse(companyID, envCfg, false, "", false, nil)

	var calendarID string
	var encrypted []byte
	var updated time.Time
	err = h.db.QueryRowContext(c.Request.Context(), `
		SELECT calendar_id, credenciales_cifradas, fecha_modificacion
		FROM configuraciones_calendario_empresa
		WHERE empresa_id=$1 AND proveedor=$2`, companyID, googleCalendarChannel,
	).Scan(&calendarID, &encrypted, &updated)
	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(c, http.StatusOK, map[string]any{"data": data})
		return
	}
	if err != nil {
		h.fail(c, "read google calendar company config", err)
		return
	}

	hasRefreshToken := false
	if len(encrypted) > 0 {
		credentials, decErr := decryptChannelCredentials(encrypted)
		if decErr != nil {
			h.fail(c, "decrypt google calendar company config", decErr)
			return
		}
		hasRefreshToken = credentials["refresh_token"] != ""
	}
	data = buildGoogleCalendarResponse(companyID, envCfg, true, calendarID, hasRefreshToken, &updated)
	writeJSON(c, http.StatusOK, map[string]any{"data": data})
}

func buildGoogleCalendarResponse(companyID int64, envCfg googleCalendarEnvConfig, configured bool, calendarID string, hasRefreshToken bool, updated *time.Time) map[string]any {
	connected := false
	switch envCfg.Mode {
	case googleCalendarModeService:
		connected = configured && strings.TrimSpace(calendarID) != ""
	case googleCalendarModeOAuth:
		connected = hasRefreshToken
	}

	modes := envCfg.AvailableModes
	if modes == nil {
		modes = []string{}
	}
	data := map[string]any{
		"configurado":          configured,
		"conectado":            connected,
		"servicio_configurado": envCfg.isConfigured(),
		"modo":                 envCfg.Mode,
		"modos_disponibles":    modes,
		"alcance":              "empresa",
		"empresa_id":           companyID,
		"calendar_id":          calendarID,
		"campos":               []string{"calendar_id"},
	}
	if envCfg.ConfigError != "" {
		data["servicio_error"] = envCfg.ConfigError
	}
	if envCfg.Mode == googleCalendarModeService && envCfg.ServiceAccount != nil {
		data["service_account_email"] = envCfg.ServiceAccount.ClientEmail
	}
	if envCfg.Mode == googleCalendarModeOAuth && envCfg.OAuth != nil {
		data["redirect_uri"] = envCfg.OAuth.RedirectURI
	} else if redirectURI := strings.TrimSpace(os.Getenv("GOOGLE_OAUTH_REDIRECT_URL")); envCfg.Mode == googleCalendarModeNone && redirectURI != "" {
		data["redirect_uri"] = redirectURI
	}
	if updated != nil {
		data["fecha_modificacion"] = *updated
	}
	return data
}

func (h *handlers) saveGoogleCalendarConfig(c *gin.Context, communityID, actorID int64) {
	var req channelConfigRequest
	if err := decodeJSON(c, &req); err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid calendar configuration")
		return
	}
	if req.CommunityID != communityID {
		writeError(c, http.StatusForbidden, "forbidden", "community mismatch")
		return
	}
	for key, value := range req.Credentials {
		if key != "calendar_id" || strings.ContainsRune(value, '\x00') {
			writeError(c, http.StatusBadRequest, "invalid_credentials", "only calendar_id can be configured per company; service credentials must be set in .env")
			return
		}
	}

	envCfg := loadGoogleCalendarEnvConfig()
	calendarID := strings.TrimSpace(req.Credentials["calendar_id"])
	if len(calendarID) > googleCalendarMaxIDLength {
		writeError(c, http.StatusBadRequest, "invalid_request", "calendar_id is too long")
		return
	}
	if calendarID == "" {
		if envCfg.Mode == googleCalendarModeService {
			writeError(c, http.StatusUnprocessableEntity, "missing_calendar_id", "calendar_id is required in service_account mode")
			return
		}
		calendarID = googleCalendarDefaultCalID
	}

	companyID, err := h.resolveCompanyID(c.Request.Context(), communityID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(c, http.StatusNotFound, "not_found", "community not found")
			return
		}
		h.fail(c, "resolve company for google calendar", err)
		return
	}

	var encrypted []byte
	var updated time.Time
	err = h.db.QueryRowContext(c.Request.Context(), `
		INSERT INTO configuraciones_calendario_empresa (empresa_id, proveedor, calendar_id, actualizado_por)
		VALUES ($1,$2,$3,$4)
		ON CONFLICT (empresa_id, proveedor) DO UPDATE
		SET calendar_id=EXCLUDED.calendar_id, actualizado_por=EXCLUDED.actualizado_por, fecha_modificacion=now()
		RETURNING credenciales_cifradas, fecha_modificacion`,
		companyID, googleCalendarChannel, calendarID, actorID,
	).Scan(&encrypted, &updated)
	if err != nil {
		h.fail(c, "save google calendar company config", err)
		return
	}

	hasRefreshToken := false
	if len(encrypted) > 0 {
		credentials, decErr := decryptChannelCredentials(encrypted)
		if decErr != nil {
			h.fail(c, "decrypt google calendar company config", decErr)
			return
		}
		hasRefreshToken = credentials["refresh_token"] != ""
	}
	data := buildGoogleCalendarResponse(companyID, envCfg, true, calendarID, hasRefreshToken, &updated)
	writeJSON(c, http.StatusOK, map[string]any{"data": data})
}

func (h *handlers) testGoogleCalendarConfig(c *gin.Context, communityID int64) {
	var req channelTestRequest
	if err := decodeJSON(c, &req); err != nil || req.CommunityID != communityID {
		writeError(c, http.StatusBadRequest, "invalid_request", "valid comunidad_id is required")
		return
	}
	envCfg := loadGoogleCalendarEnvConfig()
	if !envCfg.isConfigured() {
		msg := "configure Google Calendar service credentials in the API .env first"
		if envCfg.ConfigError != "" {
			msg = envCfg.ConfigError
		}
		writeError(c, http.StatusServiceUnavailable, "google_calendar_unconfigured", msg)
		return
	}
	companyID, err := h.resolveCompanyID(c.Request.Context(), communityID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(c, http.StatusNotFound, "not_found", "community not found")
			return
		}
		h.fail(c, "resolve company for google calendar test", err)
		return
	}

	var calendarID string
	var encrypted []byte
	err = h.db.QueryRowContext(c.Request.Context(), `
		SELECT calendar_id, credenciales_cifradas
		FROM configuraciones_calendario_empresa
		WHERE empresa_id=$1 AND proveedor=$2`, companyID, googleCalendarChannel,
	).Scan(&calendarID, &encrypted)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusConflict, "not_configured", "configure the company calendar before creating a test event")
		return
	}
	if err != nil {
		h.fail(c, "read google calendar company config for test", err)
		return
	}
	if strings.TrimSpace(calendarID) == "" {
		calendarID = googleCalendarDefaultCalID
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()

	var accessToken string
	switch envCfg.Mode {
	case googleCalendarModeService:
		accessToken, err = googleServiceAccountAccessToken(ctx, envCfg.ServiceAccount)
	case googleCalendarModeOAuth:
		if len(encrypted) == 0 {
			writeError(c, http.StatusConflict, "not_connected", "authorize Google for this company first")
			return
		}
		credentials, decErr := decryptChannelCredentials(encrypted)
		if decErr != nil {
			h.fail(c, "decrypt google calendar token for test", decErr)
			return
		}
		if credentials["refresh_token"] == "" {
			writeError(c, http.StatusConflict, "not_connected", "authorize Google for this company first")
			return
		}
		accessToken, err = googleOAuthAccessToken(ctx, envCfg.OAuth, credentials["refresh_token"])
	}
	if err != nil {
		writeError(c, http.StatusBadGateway, "provider_error", safeGoogleCalendarError(envCfg.Mode))
		return
	}

	messageID, err := createGoogleCalendarTestEvent(ctx, accessToken, calendarID)
	if err != nil {
		writeError(c, http.StatusBadGateway, "provider_error", safeGoogleCalendarError(envCfg.Mode))
		return
	}
	writeJSON(c, http.StatusOK, map[string]any{"data": map[string]any{"enviado": true, "provider_message_id": messageID}})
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
	envCfg := loadGoogleCalendarEnvConfig()
	if envCfg.Mode != googleCalendarModeOAuth || envCfg.OAuth == nil {
		msg := "configure GOOGLE_CLIENT_ID, GOOGLE_CLIENT_SECRET, and GOOGLE_OAUTH_REDIRECT_URL on the API first"
		if envCfg.Mode == googleCalendarModeService {
			msg = "Google Calendar is configured in service_account mode; OAuth authorization is not needed"
		} else if envCfg.ConfigError != "" {
			msg = envCfg.ConfigError
		}
		writeError(c, http.StatusServiceUnavailable, "google_oauth_unconfigured", msg)
		return
	}
	companyID, err := h.resolveCompanyID(c.Request.Context(), communityID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(c, http.StatusNotFound, "not_found", "community not found")
			return
		}
		h.fail(c, "resolve company for google oauth", err)
		return
	}
	state, err := signGoogleState(googleOAuthState{
		CompanyID:   companyID,
		CommunityID: communityID,
		IssuedAt:    time.Now().Unix(),
		Nonce:       randomStateNonce(),
	})
	if err != nil {
		h.fail(c, "sign Google OAuth state", err)
		return
	}
	params := url.Values{
		"client_id":     {envCfg.OAuth.ClientID},
		"redirect_uri":  {envCfg.OAuth.RedirectURI},
		"response_type": {"code"},
		"scope":         {googleCalendarScope},
		"access_type":   {"offline"},
		"prompt":        {"consent"},
		"state":         {state},
	}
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
	if err != nil || time.Since(time.Unix(state.IssuedAt, 0)) > 10*time.Minute || time.Until(time.Unix(state.IssuedAt, 0)) > time.Minute || state.CompanyID <= 0 || state.Nonce == "" {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	envCfg := loadGoogleCalendarEnvConfig()
	if envCfg.Mode != googleCalendarModeOAuth || envCfg.OAuth == nil {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 12*time.Second)
	defer cancel()
	form := url.Values{
		"code":          {c.Query("code")},
		"client_id":     {envCfg.OAuth.ClientID},
		"client_secret": {envCfg.OAuth.ClientSecret},
		"redirect_uri":  {envCfg.OAuth.RedirectURI},
		"grant_type":    {"authorization_code"},
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, googleDefaultTokenURI, strings.NewReader(form.Encode()))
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
	plain, err := json.Marshal(channelCredentials{"refresh_token": tokenResponse.RefreshToken})
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	updated, err := encryptChannelCredentials(plain)
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	_, err = h.db.ExecContext(ctx, `
		INSERT INTO configuraciones_calendario_empresa (empresa_id, proveedor, calendar_id, credenciales_cifradas, fecha_modificacion)
		VALUES ($1,$2,$3,$4,now())
		ON CONFLICT (empresa_id, proveedor) DO UPDATE
		SET credenciales_cifradas=EXCLUDED.credenciales_cifradas, fecha_modificacion=now()`,
		state.CompanyID, googleCalendarChannel, googleCalendarDefaultCalID, updated,
	)
	if err != nil {
		c.Redirect(http.StatusSeeOther, redirect)
		return
	}
	c.Redirect(http.StatusSeeOther, frontend+"/dashboard/configuracion-canales?google=connected")
}

func googleOAuthAccessToken(ctx context.Context, cfg *googleOAuthEnvConfig, refreshToken string) (string, error) {
	if cfg == nil {
		return "", errors.New("Google OAuth is not configured")
	}
	form := url.Values{
		"client_id":     {cfg.ClientID},
		"client_secret": {cfg.ClientSecret},
		"refresh_token": {refreshToken},
		"grant_type":    {"refresh_token"},
	}
	return exchangeGoogleToken(ctx, googleDefaultTokenURI, form)
}

func googleServiceAccountAccessToken(ctx context.Context, sa *googleServiceAccount) (string, error) {
	if sa == nil {
		return "", errors.New("Google service account is not configured")
	}
	assertion, err := signServiceAccountJWT(sa, time.Now())
	if err != nil {
		return "", err
	}
	form := url.Values{
		"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
		"assertion":  {assertion},
	}
	return exchangeGoogleToken(ctx, sa.TokenURI, form)
}

func signServiceAccountJWT(sa *googleServiceAccount, now time.Time) (string, error) {
	header, err := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT"})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(map[string]any{
		"iss":   sa.ClientEmail,
		"scope": googleCalendarScope,
		"aud":   sa.TokenURI,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
	})
	if err != nil {
		return "", err
	}
	signingInput := base64.RawURLEncoding.EncodeToString(header) + "." + base64.RawURLEncoding.EncodeToString(claims)
	digest := sha256.Sum256([]byte(signingInput))
	signature, err := rsa.SignPKCS1v15(rand.Reader, sa.PrivateKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return signingInput + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

func exchangeGoogleToken(ctx context.Context, tokenURI string, form url.Values) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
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

func createGoogleCalendarTestEvent(ctx context.Context, accessToken, calendarID string) (string, error) {
	start := time.Now().Add(googleCalendarTestStartLead).UTC()
	end := start.Add(googleCalendarTestDuration)
	body, err := json.Marshal(map[string]any{
		"summary":     "Prueba de notificaciones ALIQUO",
		"description": "Evento creado para verificar la integración de ALIQUO.",
		"start":       map[string]string{"dateTime": start.Format(time.RFC3339)},
		"end":         map[string]string{"dateTime": end.Format(time.RFC3339)},
	})
	if err != nil {
		return "", err
	}
	endpoint := "https://www.googleapis.com/calendar/v3/calendars/" + url.PathEscape(calendarID) + "/events"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("Content-Type", "application/json")
	return providerRequest(&http.Client{Timeout: 12 * time.Second}, req)
}

func safeGoogleCalendarError(mode string) string {
	if mode == googleCalendarModeService {
		return "No se pudo crear el evento de prueba. Verifica que el calendario exista y esté compartido con el correo de la cuenta de servicio."
	}
	return "No se pudo crear el evento de prueba. Revisa la autorización de Google y el ID del calendario."
}
