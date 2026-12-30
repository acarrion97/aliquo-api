package api

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/big"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Claim keys que Supabase Auth (GoTrue) incluye en cada access token.
const (
	claimSubject = "sub"
	claimRole    = "role"
	claimEmail   = "email"
	claimIssuer  = "iss"

	jwksCacheTTL       = 10 * time.Minute
	jwksRefreshBackoff = 30 * time.Second
)

type jwkKey struct {
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	Alg string `json:"alg"`
	Use string `json:"use"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
	N   string `json:"n"`
	E   string `json:"e"`
}

type jwkDocument struct {
	Keys []jwkKey `json:"keys"`
}

type parsedJWK struct {
	alg string
	key any
}

type jwksCache struct {
	url         string
	client      *http.Client
	mu          sync.RWMutex
	keys        map[string]parsedJWK
	fetchedAt   time.Time
	lastAttempt time.Time
}

func resolveJWKSURL() string {
	if explicit := strings.TrimSpace(os.Getenv("JWT_JWKS_URL")); explicit != "" {
		return explicit
	}
	if supabaseURL := strings.TrimSpace(os.Getenv("SUPABASE_URL")); supabaseURL != "" {
		return strings.TrimRight(supabaseURL, "/") + "/auth/v1/.well-known/jwks.json"
	}
	return ""
}

func newJWKSCache(url string) *jwksCache {
	return &jwksCache{
		url:    url,
		client: &http.Client{Timeout: 5 * time.Second},
		keys:   make(map[string]parsedJWK),
	}
}

func (c *jwksCache) lookupKey(kid, alg string) (any, error) {
	c.mu.RLock()
	cached, found, fresh := c.findLocked(kid, alg)
	c.mu.RUnlock()

	if found && fresh {
		return cached, nil
	}

	if err := c.refresh(found); err != nil {
		// Si ya teníamos una clave en caché y la recarga falló, la usamos
		// para no tumbar la API por un corte momentáneo de Supabase.
		if found {
			slog.Warn("jwks refresh fallo; usando cache", "err", err)
			return cached, nil
		}
		return nil, err
	}

	c.mu.RLock()
	cached, found, _ = c.findLocked(kid, alg)
	c.mu.RUnlock()
	if !found {
		return nil, fmt.Errorf("clave jwks no encontrada (kid=%q, alg=%q)", kid, alg)
	}
	return cached, nil
}

func (c *jwksCache) findLocked(kid, alg string) (any, bool, bool) {
	fresh := !c.fetchedAt.IsZero() && time.Since(c.fetchedAt) < jwksCacheTTL
	if kid != "" {
		entry, ok := c.keys[kid]
		if !ok || !jwkMatchesAlg(entry, alg) {
			return nil, false, fresh
		}
		return entry.key, true, fresh
	}
	var match any
	for _, entry := range c.keys {
		if !jwkMatchesAlg(entry, alg) {
			continue
		}
		if match != nil {
			// Ambiguo sin kid.
			return nil, false, fresh
		}
		match = entry.key
	}
	return match, match != nil, fresh
}

func jwkMatchesAlg(entry parsedJWK, alg string) bool {
	if entry.alg != "" && entry.alg != alg {
		return false
	}
	switch alg {
	case jwt.SigningMethodES256.Alg():
		_, ok := entry.key.(*ecdsa.PublicKey)
		return ok
	case jwt.SigningMethodRS256.Alg():
		_, ok := entry.key.(*rsa.PublicKey)
		return ok
	default:
		return false
	}
}

func (c *jwksCache) refresh(haveCached bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.fetchedAt.IsZero() && time.Since(c.fetchedAt) < jwksCacheTTL && haveCached {
		return nil
	}
	if !c.lastAttempt.IsZero() && time.Since(c.lastAttempt) < jwksRefreshBackoff {
		return fmt.Errorf("jwks refresh omitido por backoff")
	}
	c.lastAttempt = time.Now()

	req, err := http.NewRequest(http.MethodGet, c.url, nil)
	if err != nil {
		return err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("error consultando jwks: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks devolvio estado %d", resp.StatusCode)
	}

	var doc jwkDocument
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return fmt.Errorf("error decodificando jwks: %w", err)
	}

	parsed := make(map[string]parsedJWK, len(doc.Keys))
	for _, k := range doc.Keys {
		if k.Use != "" && k.Use != "sig" {
			continue
		}
		pub, err := parseJWKPublicKey(k)
		if err != nil {
			slog.Warn("jwk ignorada", "kid", k.Kid, "kty", k.Kty, "err", err)
			continue
		}
		id := k.Kid
		if id == "" {
			id = fmt.Sprintf("unnamed-%d", len(parsed))
		}
		parsed[id] = parsedJWK{alg: k.Alg, key: pub}
	}
	if len(parsed) == 0 {
		return fmt.Errorf("jwks sin claves de firma utilizables")
	}

	c.keys = parsed
	c.fetchedAt = time.Now()
	return nil
}

func parseJWKPublicKey(k jwkKey) (any, error) {
	switch k.Kty {
	case "EC":
		if k.Crv != "P-256" {
			return nil, fmt.Errorf("curva EC no soportada: %q", k.Crv)
		}
		xb, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil {
			return nil, fmt.Errorf("coordenada x invalida: %w", err)
		}
		yb, err := base64.RawURLEncoding.DecodeString(k.Y)
		if err != nil {
			return nil, fmt.Errorf("coordenada y invalida: %w", err)
		}
		curve := elliptic.P256()
		x := new(big.Int).SetBytes(xb)
		y := new(big.Int).SetBytes(yb)
		if !curve.IsOnCurve(x, y) {
			return nil, fmt.Errorf("punto EC fuera de la curva P-256")
		}
		return &ecdsa.PublicKey{Curve: curve, X: x, Y: y}, nil

	case "RSA":
		nb, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			return nil, fmt.Errorf("modulo RSA invalido: %w", err)
		}
		eb, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			return nil, fmt.Errorf("exponente RSA invalido: %w", err)
		}
		n := new(big.Int).SetBytes(nb)
		e := int(new(big.Int).SetBytes(eb).Int64())
		if n.Sign() <= 0 || e <= 0 {
			return nil, fmt.Errorf("parametros RSA invalidos")
		}
		return &rsa.PublicKey{N: n, E: e}, nil

	default:
		return nil, fmt.Errorf("tipo de clave no soportado: %q", k.Kty)
	}
}

// withAuth valida el JWT emitido por Supabase Auth. Se monta solo en las
// rutas de datos: /healthz, / y /api/v1/version quedan abiertas para que
// el healthcheck de Docker y las sondas sigan funcionando.
//
// Soporta claves asimétricas vía JWKS (ES256/RS256, proyectos modernos de
// Supabase Cloud) mediante JWT_JWKS_URL o SUPABASE_URL, y claves simétricas
// legacy (HS256) mediante JWT_SECRET.
//
// Si ni JWT_SECRET ni JWKS están configurados el middleware no bloquea nada,
// para no romper despliegues que todavía no tengan Auth configurado; deja
// constancia con una cabecera para que se detecte en navegador y en curl.
func withAuth() gin.HandlerFunc {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	issuer := strings.TrimSpace(os.Getenv("JWT_ISSUER"))
	jwksURL := resolveJWKSURL()

	var jwks *jwksCache
	validMethods := make([]string, 0, 3)
	if secret != "" {
		validMethods = append(validMethods, jwt.SigningMethodHS256.Alg())
	}
	if jwksURL != "" {
		jwks = newJWKSCache(jwksURL)
		validMethods = append(validMethods,
			jwt.SigningMethodES256.Alg(),
			jwt.SigningMethodRS256.Alg(),
		)
		slog.Info("jwks habilitado para validacion jwt", "url", jwksURL)
	}

	if len(validMethods) == 0 {
		slog.Warn("JWT_SECRET y SUPABASE_URL/JWT_JWKS_URL no definidos: las rutas de datos quedan sin autenticar")
		return func(c *gin.Context) {
			c.Header("X-Auth-Disabled", "true")
			// authz.go consulta esta marca: sin sesion validada no hay
			// actor que autorizar, y la API queda en modo abierto (el
			// comportamiento preexistente de este arranque sin Auth).
			c.Set("auth.disabled", true)
			c.Next()
		}
	}

	return func(c *gin.Context) {
		raw := c.GetHeader("Authorization")
		if raw == "" {
			abortAuth(c, http.StatusUnauthorized, "unauthorized", "falta la cabecera Authorization")
			return
		}

		const prefix = "bearer "
		if len(raw) <= len(prefix) || !strings.EqualFold(raw[:len(prefix)], prefix) {
			abortAuth(c, http.StatusUnauthorized, "unauthorized", "el token debe enviarse como Bearer")
			return
		}
		tokenStr := strings.TrimSpace(raw[len(prefix):])

		claims := jwt.MapClaims{}
		opts := []jwt.ParserOption{
			jwt.WithValidMethods(validMethods),
			jwt.WithExpirationRequired(),
		}
		// El emisor solo se valida si está configurado: evita romper por un
		// desajuste de URL entre GoTrue y la API.
		if issuer != "" {
			opts = append(opts, jwt.WithIssuer(issuer))
		}

		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
			alg := t.Method.Alg()
			switch alg {
			case jwt.SigningMethodHS256.Alg():
				if secret == "" {
					return nil, fmt.Errorf("HS256 no habilitado: falta JWT_SECRET")
				}
				return []byte(secret), nil
			case jwt.SigningMethodES256.Alg(), jwt.SigningMethodRS256.Alg():
				if jwks == nil {
					return nil, fmt.Errorf("%s no habilitado: falta JWT_JWKS_URL o SUPABASE_URL", alg)
				}
				kid, _ := t.Header["kid"].(string)
				return jwks.lookupKey(kid, alg)
			default:
				return nil, fmt.Errorf("metodo de firma no soportado: %v", t.Header["alg"])
			}
		}, opts...)

		if err != nil || !token.Valid {
			// El detalle solo va al log: no se filtra al cliente.
			if err != nil {
				slog.Warn("jwt rechazado", "err", err, "path", c.Request.URL.Path)
			}
			abortAuth(c, http.StatusUnauthorized, "unauthorized", "token invalido o expirado")
			return
		}

		// El rol decide más adelante qué puede hacer cada usuario.
		c.Set("auth.sub", claimString(claims, claimSubject))
		c.Set("auth.role", claimString(claims, claimRole))
		c.Set("auth.email", claimString(claims, claimEmail))
		c.Set("auth.issuer", claimString(claims, claimIssuer))

		c.Next()
	}
}

// claimString lee un claim de tipo texto; cualquier otro tipo (números,
// nulos) se devuelve como cadena vacía en lugar de hacer paniquear.
func claimString(claims jwt.MapClaims, key string) string {
	if v, ok := claims[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func abortAuth(c *gin.Context, status int, code, message string) {
	writeError(c, status, code, message)
	c.Abort()
}
