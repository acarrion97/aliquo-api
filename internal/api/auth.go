package api

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// Claim keys que Supabase Auth (GoTrue) incluye en cada access token.
const (
	claimSubject = "sub"
	claimRole    = "role"
	claimEmail   = "email"
	claimIssuer  = "iss"
)

// withAuth valida el JWT emitido por Supabase Auth. Se monta solo en las
// rutas de datos: /healthz, / y /api/v1/version quedan abiertas para que
// el healthcheck de Docker y las sondas sigan funcionando.
//
// Si JWT_SECRET no está definido el middleware no bloquea nada, para no
// romper despliegues que todavía no tengan Auth configurado; deja constancia
// con una cabecera para que se detecte en navegador y en curl.
func withAuth() gin.HandlerFunc {
	secret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	issuer := strings.TrimSpace(os.Getenv("JWT_ISSUER"))

	if secret == "" {
		slog.Warn("JWT_SECRET no definido: las rutas de datos quedan sin autenticar")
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
			jwt.WithValidMethods([]string{"HS256"}),
			jwt.WithExpirationRequired(),
		}
		// El emisor solo se valida si está configurado: evita romper por un
		// desajuste de URL entre GoTrue y la API.
		if issuer != "" {
			opts = append(opts, jwt.WithIssuer(issuer))
		}

		token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("metodo de firma no soportado: %v", t.Header["alg"])
			}
			return []byte(secret), nil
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
