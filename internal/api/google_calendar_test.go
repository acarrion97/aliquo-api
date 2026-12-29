package api

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"strings"
	"testing"
	"time"
)

func generateTestServiceAccountJSON(t *testing.T, email, tokenURI string) (string, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate rsa key: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("marshal pkcs8 key: %v", err)
	}
	pemBytes := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	raw, err := json.Marshal(map[string]string{
		"type":         "service_account",
		"client_email": email,
		"private_key":  string(pemBytes),
		"token_uri":    tokenURI,
	})
	if err != nil {
		t.Fatalf("marshal service account json: %v", err)
	}
	return string(raw), key
}

func clearGoogleCalendarEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"GOOGLE_CALENDAR_MODE",
		"GOOGLE_SERVICE_ACCOUNT_JSON",
		"GOOGLE_CLIENT_ID",
		"GOOGLE_CLIENT_SECRET",
		"GOOGLE_OAUTH_REDIRECT_URL",
	} {
		t.Setenv(k, "")
	}
}

func TestLoadGoogleCalendarEnvConfig(t *testing.T) {
	saJSON, _ := generateTestServiceAccountJSON(t, "calendar@test.iam.gserviceaccount.com", "")
	saBase64 := base64.StdEncoding.EncodeToString([]byte(saJSON))

	t.Run("none configured", func(t *testing.T) {
		clearGoogleCalendarEnv(t)
		cfg := loadGoogleCalendarEnvConfig()
		if cfg.Mode != googleCalendarModeNone || cfg.isConfigured() {
			t.Fatalf("expected unconfigured mode, got %+v", cfg)
		}
		if cfg.ConfigError != "" {
			t.Fatalf("expected empty config error, got %q", cfg.ConfigError)
		}
	})

	t.Run("service account raw json", func(t *testing.T) {
		clearGoogleCalendarEnv(t)
		t.Setenv("GOOGLE_SERVICE_ACCOUNT_JSON", saJSON)
		cfg := loadGoogleCalendarEnvConfig()
		if cfg.Mode != googleCalendarModeService || !cfg.isConfigured() {
			t.Fatalf("expected service_account mode, got %+v", cfg)
		}
		if cfg.ServiceAccount == nil || cfg.ServiceAccount.ClientEmail != "calendar@test.iam.gserviceaccount.com" {
			t.Fatalf("unexpected service account: %+v", cfg.ServiceAccount)
		}
		if cfg.ServiceAccount.TokenURI != googleDefaultTokenURI {
			t.Fatalf("expected default token URI, got %q", cfg.ServiceAccount.TokenURI)
		}
	})

	t.Run("service account base64 json", func(t *testing.T) {
		clearGoogleCalendarEnv(t)
		t.Setenv("GOOGLE_SERVICE_ACCOUNT_JSON", saBase64)
		cfg := loadGoogleCalendarEnvConfig()
		if cfg.Mode != googleCalendarModeService || cfg.ServiceAccount == nil {
			t.Fatalf("expected service_account mode from base64, got %+v", cfg)
		}
	})

	t.Run("oauth configured", func(t *testing.T) {
		clearGoogleCalendarEnv(t)
		t.Setenv("GOOGLE_CLIENT_ID", "client-id")
		t.Setenv("GOOGLE_CLIENT_SECRET", "client-secret")
		t.Setenv("GOOGLE_OAUTH_REDIRECT_URL", "https://api.example.com/callback")
		cfg := loadGoogleCalendarEnvConfig()
		if cfg.Mode != googleCalendarModeOAuth || cfg.OAuth == nil {
			t.Fatalf("expected oauth mode, got %+v", cfg)
		}
		if cfg.OAuth.RedirectURI != "https://api.example.com/callback" {
			t.Fatalf("unexpected redirect URI: %q", cfg.OAuth.RedirectURI)
		}
	})

	t.Run("both configured defaults to service account and honors override", func(t *testing.T) {
		clearGoogleCalendarEnv(t)
		t.Setenv("GOOGLE_SERVICE_ACCOUNT_JSON", saJSON)
		t.Setenv("GOOGLE_CLIENT_ID", "client-id")
		t.Setenv("GOOGLE_CLIENT_SECRET", "client-secret")
		t.Setenv("GOOGLE_OAUTH_REDIRECT_URL", "https://api.example.com/callback")

		cfg := loadGoogleCalendarEnvConfig()
		if cfg.Mode != googleCalendarModeService || len(cfg.AvailableModes) != 2 {
			t.Fatalf("expected default service_account with 2 available modes, got %+v", cfg)
		}

		t.Setenv("GOOGLE_CALENDAR_MODE", "oauth")
		cfg = loadGoogleCalendarEnvConfig()
		if cfg.Mode != googleCalendarModeOAuth {
			t.Fatalf("expected oauth override, got %+v", cfg)
		}
	})

	t.Run("invalid mode and malformed service account", func(t *testing.T) {
		clearGoogleCalendarEnv(t)
		t.Setenv("GOOGLE_CALENDAR_MODE", "magic")
		cfg := loadGoogleCalendarEnvConfig()
		if cfg.Mode != googleCalendarModeNone || cfg.ConfigError == "" {
			t.Fatalf("expected config error for invalid mode, got %+v", cfg)
		}

		clearGoogleCalendarEnv(t)
		secretSentinel := "SUPER_SECRET_KEY_VALUE"
		t.Setenv("GOOGLE_SERVICE_ACCOUNT_JSON", `{"client_email":"a@b.com","private_key":"`+secretSentinel+`"}`)
		cfg = loadGoogleCalendarEnvConfig()
		if cfg.Mode != googleCalendarModeNone || cfg.ConfigError == "" {
			t.Fatalf("expected config error for bad private key, got %+v", cfg)
		}
		if strings.Contains(cfg.ConfigError, secretSentinel) {
			t.Fatalf("config error leaked secret material: %q", cfg.ConfigError)
		}
	})
}

func TestSignServiceAccountJWT(t *testing.T) {
	saJSON, key := generateTestServiceAccountJSON(t, "svc@aliquo.iam.gserviceaccount.com", "https://oauth2.googleapis.com/token")
	sa, err := parseGoogleServiceAccount(saJSON)
	if err != nil {
		t.Fatalf("parseGoogleServiceAccount failed: %v", err)
	}
	now := time.Unix(1700000000, 0)
	token, err := signServiceAccountJWT(sa, now)
	if err != nil {
		t.Fatalf("signServiceAccountJWT failed: %v", err)
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("expected 3 JWT segments, got %d", len(parts))
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		t.Fatalf("decode signature: %v", err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(&key.PublicKey, crypto.SHA256, digest[:], sig); err != nil {
		t.Fatalf("invalid JWT signature: %v", err)
	}
	claimsBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatalf("decode claims: %v", err)
	}
	var claims map[string]any
	if err := json.Unmarshal(claimsBytes, &claims); err != nil {
		t.Fatalf("unmarshal claims: %v", err)
	}
	if claims["iss"] != "svc@aliquo.iam.gserviceaccount.com" || claims["scope"] != googleCalendarScope {
		t.Fatalf("unexpected JWT claims: %#v", claims)
	}
}

func TestBuildGoogleCalendarResponse(t *testing.T) {
	saJSON, _ := generateTestServiceAccountJSON(t, "svc@aliquo.iam.gserviceaccount.com", "")
	sa, err := parseGoogleServiceAccount(saJSON)
	if err != nil {
		t.Fatalf("parse sa: %v", err)
	}

	now := time.Now()
	saCfg := googleCalendarEnvConfig{
		Mode:           googleCalendarModeService,
		AvailableModes: []string{googleCalendarModeService},
		ServiceAccount: sa,
	}
	resp := buildGoogleCalendarResponse(42, saCfg, true, "empresa@group.calendar.google.com", false, &now)
	if resp["alcance"] != "empresa" || resp["empresa_id"] != int64(42) || resp["conectado"] != true {
		t.Fatalf("unexpected service_account response: %#v", resp)
	}
	if resp["service_account_email"] != "svc@aliquo.iam.gserviceaccount.com" {
		t.Fatalf("missing service_account_email: %#v", resp)
	}
	if _, leaked := resp["private_key"]; leaked {
		t.Fatalf("response must not include private_key")
	}

	oauthCfg := googleCalendarEnvConfig{
		Mode:           googleCalendarModeOAuth,
		AvailableModes: []string{googleCalendarModeOAuth},
		OAuth:          &googleOAuthEnvConfig{ClientID: "id", ClientSecret: "secret", RedirectURI: "https://api.example.com/cb"},
	}
	resp = buildGoogleCalendarResponse(42, oauthCfg, true, "primary", false, &now)
	if resp["conectado"] != false || resp["redirect_uri"] != "https://api.example.com/cb" {
		t.Fatalf("unexpected oauth pending response: %#v", resp)
	}
	resp = buildGoogleCalendarResponse(42, oauthCfg, true, "primary", true, &now)
	if resp["conectado"] != true {
		t.Fatalf("expected connected oauth response when refresh token exists: %#v", resp)
	}
}

func TestGoogleOAuthStateRoundTrip(t *testing.T) {
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	t.Setenv("NOTIFICATION_CONFIG_KEY", key)

	want := googleOAuthState{CompanyID: 7, CommunityID: 15, IssuedAt: 1700000000, Nonce: "abc123"}
	signed, err := signGoogleState(want)
	if err != nil {
		t.Fatalf("signGoogleState: %v", err)
	}
	got, err := verifyGoogleState(signed)
	if err != nil {
		t.Fatalf("verifyGoogleState: %v", err)
	}
	if got != want {
		t.Fatalf("state = %+v, want %+v", got, want)
	}
	if _, err := verifyGoogleState(signed + "x"); err == nil {
		t.Fatal("expected tampered state to fail verification")
	}
}
