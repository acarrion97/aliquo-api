package api_test

// Pruebas de autorizacion server-side (P0): el endpoint generico debe
// filtrar por comunidad en el servidor y las operaciones sensibles
// (invitaciones, QR) deben validar rol, emisor y relacion vigente, aunque
// la peticion se haga llamando directamente a la API.
//
// No hay base de datos real: se registra un driver falso de database/sql
// que responde con filas guionizadas y registra cada consulta, de modo que
// se puede comprobar tanto la respuesta HTTP como el SQL que salio hacia la
// base (por ejemplo, que nunca se emitio un INSERT rechazado).

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/acarrion97/aliquo-api/internal/api"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

/* ----------------------------- driver fake ---------------------------- */

type scriptedQuery struct {
	match string // subcadena que debe aparecer en el SQL
	cols  []string
	rows  [][]driver.Value
	err   error
}

type queryLog struct {
	sql  string
	args []any
}

type fakeStore struct {
	mu      sync.Mutex
	script  []scriptedQuery
	queries []queryLog
}

var fakeDB = &fakeStore{}

func (f *fakeStore) reset(script ...scriptedQuery) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.script = script
	f.queries = nil
}

func (f *fakeStore) record(query string, args []any) (scriptedQuery, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queries = append(f.queries, queryLog{sql: query, args: args})
	for _, s := range f.script {
		if strings.Contains(query, s.match) {
			return s, true
		}
	}
	return scriptedQuery{}, false
}

func (f *fakeStore) queriesContaining(sub string) []queryLog {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []queryLog
	for _, q := range f.queries {
		if strings.Contains(q.sql, sub) {
			out = append(out, q)
		}
	}
	return out
}

func (f *fakeStore) query(query string, args []any) (driver.Rows, error) {
	s, ok := f.record(query, args)
	if !ok {
		return nil, errors.New("consulta sin guionizar: " + query)
	}
	if s.err != nil {
		return nil, s.err
	}
	return &fakeRows{cols: s.cols, data: s.rows}, nil
}

func (f *fakeStore) exec(query string, args []any) (driver.Result, error) {
	s, ok := f.record(query, args)
	if !ok {
		return nil, errors.New("exec sin guionizar: " + query)
	}
	if s.err != nil {
		return nil, s.err
	}
	return driver.RowsAffected(int64(len(s.rows))), nil
}

type fakeRows struct {
	cols []string
	data [][]driver.Value
	pos  int
}

func (r *fakeRows) Columns() []string { return r.cols }
func (r *fakeRows) Close() error      { return nil }
func (r *fakeRows) Next(dest []driver.Value) error {
	if r.pos >= len(r.data) {
		return io.EOF
	}
	row := r.data[r.pos]
	r.pos++
	if len(row) != len(dest) {
		return errors.New("fila con cantidad de columnas inesperada")
	}
	copy(dest, row)
	return nil
}

type authzFakeDriver struct{}

func (authzFakeDriver) Open(string) (driver.Conn, error) { return authzFakeConn{}, nil }

type authzFakeConn struct{}

func (authzFakeConn) Prepare(string) (driver.Stmt, error) { return nil, driver.ErrSkip }
func (authzFakeConn) Close() error                        { return nil }

// CheckNamedValue acepta los argumentos tal cual (incluidos []int64 de
// ANY($1)), igual que hace el driver pgx en produccion.
func (authzFakeConn) CheckNamedValue(*driver.NamedValue) error { return nil }
func (authzFakeConn) Begin() (driver.Tx, error) {
	return nil, errors.New("transacciones no soportadas por el driver fake")
}

func namedToAny(args []driver.NamedValue) []any {
	out := make([]any, len(args))
	for i, a := range args {
		out[i] = a.Value
	}
	return out
}

func (authzFakeConn) QueryContext(_ context.Context, q string, args []driver.NamedValue) (driver.Rows, error) {
	return fakeDB.query(q, namedToAny(args))
}

func (authzFakeConn) ExecContext(_ context.Context, q string, args []driver.NamedValue) (driver.Result, error) {
	return fakeDB.exec(q, namedToAny(args))
}

func init() { sql.Register("authz-fake", authzFakeDriver{}) }

/* ------------------------------ utilidades ---------------------------- */

const testJWTSecret = "authz-test-secret"

func authToken(t *testing.T, email string) string {
	t.Helper()
	claims := jwt.MapClaims{
		"sub":   "test-subject",
		"email": email,
		"exp":   time.Now().Add(time.Hour).Unix(),
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(testJWTSecret))
	if err != nil {
		t.Fatalf("no se pudo firmar el token: %v", err)
	}
	return token
}

func newAuthzRouter(t *testing.T) *gin.Engine {
	t.Helper()
	t.Setenv("JWT_SECRET", testJWTSecret)
	gin.SetMode(gin.TestMode)
	db, err := sql.Open("authz-fake", "")
	if err != nil {
		t.Fatalf("abrir driver fake: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return api.NewRouter(slog.New(slog.NewTextHandler(io.Discard, nil)), db)
}

func do(t *testing.T, handler *gin.Engine, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

func status(t *testing.T, recorder *httptest.ResponseRecorder, want int, label string) {
	t.Helper()
	if recorder.Code != want {
		t.Fatalf("%s: esperaba %d, llego %d: %s", label, want, recorder.Code, recorder.Body.String())
	}
}

func decodeBody(t *testing.T, recorder *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("respuesta no es JSON: %v (%s)", err, recorder.Body.String())
	}
	return payload
}

/* ------------------------- guiones de datos --------------------------- */

func actorScript(usuarioID, empresaID, personaID int64) scriptedQuery {
	return scriptedQuery{
		match: "SELECT usuario_id, empresa_id, persona_id FROM usuarios",
		cols:  []string{"usuario_id", "empresa_id", "persona_id"},
		rows:  [][]driver.Value{{usuarioID, empresaID, personaID}},
	}
}

func membershipScript(communityID int64, roleName string, perms ...string) scriptedQuery {
	rows := make([][]driver.Value, 0, len(perms)+1)
	if len(perms) == 0 {
		rows = append(rows, []driver.Value{communityID, roleName, nil})
	}
	for _, p := range perms {
		rows = append(rows, []driver.Value{communityID, roleName, p})
	}
	return scriptedQuery{
		match: "FROM membresias m",
		cols:  []string{"comunidad_id", "nombre", "nombre"},
		rows:  rows,
	}
}

func companiesScript(empresaID int64) scriptedQuery {
	return scriptedQuery{
		match: "SELECT DISTINCT c.empresa_id",
		cols:  []string{"empresa_id"},
		rows:  [][]driver.Value{{empresaID}},
	}
}

// residente: usuario 5, persona 7, empresa 1, miembro de la comunidad 1.
func residentScript() []scriptedQuery {
	return []scriptedQuery{
		actorScript(5, 1, 7),
		membershipScript(1, "Inquilino/Residente",
			"cargos:read", "pagos:read", "pagos:create",
			"invitaciones:read", "invitaciones:create", "invitaciones:update",
			"credenciales-qr:read"),
		companiesScript(1),
	}
}

/* -------------------------------- pruebas ----------------------------- */

// La lista generica llega al servidor ya filtrada por las comunidades del
// actor: no se consulta la tabla completa.
func TestListIsScopedToActorCommunities(t *testing.T) {
	fakeDB.reset(append(residentScript(), scriptedQuery{
		match: "SELECT * FROM cargos WHERE comunidad_id = ANY($1) ORDER BY cargo_id",
		cols:  []string{"cargo_id", "comunidad_id", "monto"},
		rows: [][]driver.Value{
			{int64(10), int64(1), 50.0},
			{int64(11), int64(1), 60.0},
		},
	})...)

	handler := newAuthzRouter(t)
	recorder := do(t, handler, http.MethodGet, "/api/v1/cargos",
		authToken(t, "residente@aliquo.test"), "")
	status(t, recorder, http.StatusOK, "listado de cargos")

	data := decodeBody(t, recorder)["data"]
	rows, ok := data.([]any)
	if !ok || len(rows) != 2 {
		t.Fatalf("esperaba 2 filas propias, llego %#v", data)
	}

	queries := fakeDB.queriesContaining("FROM cargos")
	if len(queries) != 1 {
		t.Fatalf("esperaba una consulta de cargos, llego %d", len(queries))
	}
	if !strings.Contains(queries[0].sql, "WHERE comunidad_id = ANY($1)") {
		t.Fatalf("la consulta no esta filtrada por comunidad: %s", queries[0].sql)
	}
	ids, ok := queries[0].args[0].([]int64)
	if !ok || len(ids) != 1 || ids[0] != 1 {
		t.Fatalf("el alcance debe ser solo la comunidad 1, llego %#v", queries[0].args[0])
	}
}

// Una pantalla que el rol no tiene no genera ninguna consulta a la tabla.
func TestListNeverQueriesEntitiesOutsideRoleScreens(t *testing.T) {
	fakeDB.reset(residentScript()...)

	handler := newAuthzRouter(t)
	recorder := do(t, handler, http.MethodGet, "/api/v1/cuentas-receptoras",
		authToken(t, "residente@aliquo.test"), "")
	status(t, recorder, http.StatusOK, "cuentas receptoras")

	if rows := decodeBody(t, recorder)["data"]; len(rows.([]any)) != 0 {
		t.Fatalf("se esperaba lista vacia, llego %#v", rows)
	}
	if queries := fakeDB.queriesContaining("cuentas_receptoras"); len(queries) != 0 {
		t.Fatalf("no se debio consultar cuentas_receptoras: %s", queries[0].sql)
	}
}

// Alta en una comunidad ajena: 403 y sin INSERT.
func TestCreateRejectsForeignCommunity(t *testing.T) {
	fakeDB.reset(residentScript()...)

	handler := newAuthzRouter(t)
	body := `{"monto":50,"metodo_pago":"transferencia","comunidad_id":2,"unidad_id":1,` +
		`"reportado_por":5,"fecha_reporte":"2026-12-01T00:00:00Z","cuenta_receptora_id":1,"estado":"reportado"}`
	recorder := do(t, handler, http.MethodPost, "/api/v1/pagos",
		authToken(t, "residente@aliquo.test"), body)
	status(t, recorder, http.StatusForbidden, "pago en comunidad ajena")

	if queries := fakeDB.queriesContaining("INSERT INTO pagos"); len(queries) != 0 {
		t.Fatalf("no se debio insertar el pago: %s", queries[0].sql)
	}
}

// Sin relacion vigente con permiso de invitar no se crea la invitacion.
func TestInvitationRequiresActiveRelationshipWithInvitePermission(t *testing.T) {
	fakeDB.reset(append(residentScript(),
		scriptedQuery{
			match: "SELECT comunidad_id FROM unidades WHERE unidad_id = $1",
			cols:  []string{"comunidad_id"},
			rows:  [][]driver.Value{{int64(1)}},
		},
		scriptedQuery{
			match: "SELECT relacion_unidad_id",
			err:   sql.ErrNoRows,
		},
	)...)

	handler := newAuthzRouter(t)
	body := `{"validez_inicio":"2026-12-01T10:00:00Z","validez_final":"2026-12-01T12:00:00Z",` +
		`"usuario_id":5,"unidad_id":3,"comunidad_id":1,"tipo_invitacion":"puntual","estado":"vigente"}`
	recorder := do(t, handler, http.MethodPost, "/api/v1/invitaciones",
		authToken(t, "residente@aliquo.test"), body)
	status(t, recorder, http.StatusForbidden, "invitacion sin relacion")

	errObj, _ := decodeBody(t, recorder)["error"].(map[string]any)
	if code := errObj["code"]; code != "invite_relationship_required" {
		t.Fatalf("codigo de error inesperado: %#v", code)
	}
	if queries := fakeDB.queriesContaining("INSERT INTO invitaciones"); len(queries) != 0 {
		t.Fatalf("no se debio crear la invitacion: %s", queries[0].sql)
	}
}

// Con relacion vigente y permiso de invitar si se crea.
func TestInvitationCreatedWithActiveRelationship(t *testing.T) {
	fakeDB.reset(append(residentScript(),
		scriptedQuery{
			match: "SELECT comunidad_id FROM unidades WHERE unidad_id = $1",
			cols:  []string{"comunidad_id"},
			rows:  [][]driver.Value{{int64(1)}},
		},
		scriptedQuery{
			match: "SELECT relacion_unidad_id",
			cols:  []string{"relacion_unidad_id"},
			rows:  [][]driver.Value{{int64(77)}},
		},
		scriptedQuery{
			match: "INSERT INTO invitaciones (",
			cols:  []string{"invitacion_id"},
			rows:  [][]driver.Value{{int64(42)}},
		},
	)...)

	handler := newAuthzRouter(t)
	body := `{"validez_inicio":"2026-12-01T10:00:00Z","validez_final":"2026-12-01T12:00:00Z",` +
		`"usuario_id":5,"unidad_id":3,"comunidad_id":1,"relacion_unidad_id":77,` +
		`"tipo_invitacion":"puntual","estado":"vigente"}`
	recorder := do(t, handler, http.MethodPost, "/api/v1/invitaciones",
		authToken(t, "residente@aliquo.test"), body)
	status(t, recorder, http.StatusCreated, "invitacion valida")
}

// Emitir el QR de una invitacion ajena esta bloqueado: no es emisor ni
// administrador de la comunidad, y su relacion no cubre esa unidad.
func TestQRShareIsRestrictedToIssuerAdminOrRelatedResident(t *testing.T) {
	fakeDB.reset(append(residentScript(),
		scriptedQuery{
			match: "SELECT comunidad_id, usuario_id, unidad_id, estado, validez_final FROM invitaciones",
			cols:  []string{"comunidad_id", "usuario_id", "unidad_id", "estado", "validez_final"},
			rows: [][]driver.Value{
				{int64(1), int64(7), int64(9), "vigente", time.Now().Add(2 * time.Hour)},
			},
		},
		scriptedQuery{
			match: "SELECT relacion_unidad_id",
			err:   sql.ErrNoRows,
		},
	)...)

	handler := newAuthzRouter(t)
	recorder := do(t, handler, http.MethodPost, "/api/v1/invitaciones/9/qr",
		authToken(t, "residente@aliquo.test"), "")
	status(t, recorder, http.StatusForbidden, "qr de invitacion ajena")

	if queries := fakeDB.queriesContaining("INSERT INTO credenciales_qr"); len(queries) != 0 {
		t.Fatalf("no se debio emitir la credencial: %s", queries[0].sql)
	}
}

// Un guardia no llega a los datos de cobranza aunque los pida directamente.
func TestGuardCannotReadBillingEntities(t *testing.T) {
	fakeDB.reset(
		actorScript(3, 1, 3),
		membershipScript(1, "Guardia", "eventos-de-acceso:read"),
		companiesScript(1),
	)

	handler := newAuthzRouter(t)
	recorder := do(t, handler, http.MethodGet, "/api/v1/cargos",
		authToken(t, "guardia@aliquo.test"), "")
	status(t, recorder, http.StatusOK, "cargos como guardia")

	if rows := decodeBody(t, recorder)["data"]; len(rows.([]any)) != 0 {
		t.Fatalf("se esperaba lista vacia, llego %#v", rows)
	}
	if queries := fakeDB.queriesContaining("FROM cargos"); len(queries) != 0 {
		t.Fatalf("el guardia no debio consultar cargos: %s", queries[0].sql)
	}
}

// Sin token la peticion se rechaza antes de tocar la autorizacion.
func TestDataRoutesRequireToken(t *testing.T) {
	fakeDB.reset()
	handler := newAuthzRouter(t)
	recorder := do(t, handler, http.MethodGet, "/api/v1/cargos", "", "")
	status(t, recorder, http.StatusUnauthorized, "sin token")
}
