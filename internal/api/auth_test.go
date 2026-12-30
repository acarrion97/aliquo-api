package api

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func generateES256Key(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate EC key: %v", err)
	}
	return key
}

func es256JWK(kid string, pub *ecdsa.PublicKey) jwkKey {
	// Pad X and Y to 32 bytes for P-256 JWK representation.
	x := make([]byte, 32)
	y := make([]byte, 32)
	pub.X.FillBytes(x)
	pub.Y.FillBytes(y)
	return jwkKey{
		Kid: kid,
		Kty: "EC",
		Alg: "ES256",
		Use: "sig",
		Crv: "P-256",
		X:   base64.RawURLEncoding.EncodeToString(x),
		Y:   base64.RawURLEncoding.EncodeToString(y),
	}
}

func signES256Token(t *testing.T, kid string, priv *ecdsa.PrivateKey, claims jwt.MapClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	if kid != "" {
		tok.Header["kid"] = kid
	}
	signed, err := tok.SignedString(priv)
	if err != nil {
		t.Fatalf("sign ES256 token: %v", err)
	}
	return signed
}

func newProtectedTestEngine() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", withAuth(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"sub":   c.GetString("auth.sub"),
			"email": c.GetString("auth.email"),
		})
	})
	return r
}

func callProtected(r *gin.Engine, authHeader string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestWithAuthES256ViaJWKS(t *testing.T) {
	key1 := generateES256Key(t)
	otherKey := generateES256Key(t)

	var mu sync.Mutex
	doc := jwkDocument{Keys: []jwkKey{es256JWK("kid-1", &key1.PublicKey)}}

	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/v1/.well-known/jwks.json" {
			http.NotFound(w, r)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(doc)
	}))
	defer jwksSrv.Close()

	t.Setenv("JWT_SECRET", "")
	t.Setenv("JWT_JWKS_URL", "")
	t.Setenv("JWT_ISSUER", "")
	t.Setenv("SUPABASE_URL", jwksSrv.URL)

	r := newProtectedTestEngine()

	// Valid ES256 token passes.
	validTok := signES256Token(t, "kid-1", key1, jwt.MapClaims{
		"sub":   "user-1",
		"email": "admin@aliquo.test",
		"exp":   time.Now().Add(time.Hour).Unix(),
	})
	if w := callProtected(r, "Bearer "+validTok); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid ES256 token, got %d: %s", w.Code, w.Body.String())
	}

	// Token signed with a different key is rejected.
	wrongKeyTok := signES256Token(t, "kid-1", otherKey, jwt.MapClaims{
		"sub": "user-1",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	if w := callProtected(r, "Bearer "+wrongKeyTok); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong ES256 key, got %d", w.Code)
	}

	// HS256 token is rejected when JWT_SECRET is not configured.
	hsTok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user-1",
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("some-secret"))
	if err != nil {
		t.Fatalf("sign HS256 token: %v", err)
	}
	if w := callProtected(r, "Bearer "+hsTok); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for HS256 when JWT_SECRET unset, got %d", w.Code)
	}
}

func TestWithAuthHS256OnlyRejectsES256(t *testing.T) {
	t.Setenv("JWT_SECRET", "legacy-secret")
	t.Setenv("JWT_JWKS_URL", "")
	t.Setenv("SUPABASE_URL", "")
	t.Setenv("JWT_ISSUER", "")

	r := newProtectedTestEngine()

	hsTok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user-hs",
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("legacy-secret"))
	if err != nil {
		t.Fatalf("sign HS256 token: %v", err)
	}
	if w := callProtected(r, "Bearer "+hsTok); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid HS256 token, got %d: %s", w.Code, w.Body.String())
	}

	esKey := generateES256Key(t)
	esTok := signES256Token(t, "kid-1", esKey, jwt.MapClaims{
		"sub": "user-es",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	if w := callProtected(r, "Bearer "+esTok); w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for ES256 when JWKS unset, got %d", w.Code)
	}
}

func TestWithAuthES256SupportsBothHS256AndJWKS(t *testing.T) {
	esKey := generateES256Key(t)
	jwksSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(jwkDocument{Keys: []jwkKey{es256JWK("kid-1", &esKey.PublicKey)}})
	}))
	defer jwksSrv.Close()

	t.Setenv("JWT_SECRET", "legacy-secret")
	t.Setenv("JWT_JWKS_URL", jwksSrv.URL)
	t.Setenv("SUPABASE_URL", "")
	t.Setenv("JWT_ISSUER", "")

	r := newProtectedTestEngine()

	esTok := signES256Token(t, "kid-1", esKey, jwt.MapClaims{
		"sub": "user-es",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	if w := callProtected(r, "Bearer "+esTok); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for ES256, got %d: %s", w.Code, w.Body.String())
	}

	hsTok, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": "user-hs",
		"exp": time.Now().Add(time.Hour).Unix(),
	}).SignedString([]byte("legacy-secret"))
	if err != nil {
		t.Fatalf("sign HS256 token: %v", err)
	}
	if w := callProtected(r, "Bearer "+hsTok); w.Code != http.StatusOK {
		t.Fatalf("expected 200 for HS256, got %d: %s", w.Code, w.Body.String())
	}
}
