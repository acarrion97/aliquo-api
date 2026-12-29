package api

// Autorizacion server-side (P0 del informe de brechas).
//
// La interfaz oculta pantallas con la matriz de permissions.ts y con el
// catalogo RBAC (roles_permisos), pero eso no es autorizacion: cualquier
// usuario autenticado puede llamar a la API directamente. Este archivo
// aplica en el servidor las mismas reglas de rol y anade el aislamiento por
// comunidad (y por empresa para el directorio de usuarios/personas), de modo
// que una consulta generica nunca devuelva filas de otra comunidad.
//
// Reglas aplicadas por operacion:
//   - list/get/update/delete: filtro de fila inyectado en el WHERE.
//   - create: la columna de ambito del payload debe pertenecer a una
//     comunidad donde el actor tenga el rol que autoriza la accion.
//   - invitaciones: ademas, relacion unidad-persona vigente con
//     puede_invitar=true (y emisor correcto).
//   - emision de QR: emisor de la invitacion, administrador de la comunidad
//     o residente relacionado con la unidad y con permiso de invitar.
//
// Nota: si JWT_SECRET no esta definido el middleware de sesion esta
// deshabilitado y aqui no se autoriza nada (mismo comportamiento abierto que
// antes del cambio, ya documentado con un warning en auth.go).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

/* ------------------------------- roles -------------------------------- */

type roleCode string

const (
	roleSuperadmin    roleCode = "superadmin"
	roleAdministrador roleCode = "administrador"
	roleTesoreria     roleCode = "tesoreria"
	roleDirectiva     roleCode = "directiva"
	rolePropietario   roleCode = "propietario"
	roleInquilino     roleCode = "inquilino"
	roleGuardia       roleCode = "guardia"
	roleDesconocido   roleCode = "desconocido"
)

// roleSynonyms replica SYNONYMS de roles.ts (minusculas y sin acentos).
var roleSynonyms = map[roleCode][]string{
	roleSuperadmin:    {"superadmin", "super admin", "super administrador", "superadministrador", "superadmin aliquo"},
	roleAdministrador: {"administrador", "admin", "administracion", "gestor"},
	roleTesoreria:     {"tesoreria", "tesorero", "treasury"},
	roleDirectiva:     {"directiva", "directivo", "comite directivo", "comite", "board"},
	rolePropietario:   {"propietario", "dueno", "owner"},
	roleInquilino:     {"inquilino", "residente", "inquilino/residente", "tenant"},
	roleGuardia:       {"guardia", "vigilante", "seguridad", "garita", "guard"},
}

var accentToPlain = map[rune]rune{
	'á': 'a', 'à': 'a', 'ä': 'a', 'â': 'a', 'ã': 'a',
	'é': 'e', 'è': 'e', 'ë': 'e', 'ê': 'e',
	'í': 'i', 'ì': 'i', 'ï': 'i', 'î': 'i',
	'ó': 'o', 'ò': 'o', 'ö': 'o', 'ô': 'o', 'õ': 'o',
	'ú': 'u', 'ù': 'u', 'ü': 'u', 'û': 'u',
	'ñ': 'n', 'ç': 'c',
}

// normalizeRoleName convierte el nombre libre de un rol (los crea el
// administrador, Documento Maestro §04) al codigo canonico; sin coincidencia
// queda como "desconocido", que no recibe acceso (defensa por defecto).
func normalizeRoleName(nombre string) roleCode {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(nombre)) {
		if p, ok := accentToPlain[r]; ok {
			b.WriteRune(p)
			continue
		}
		b.WriteRune(r)
	}
	clean := strings.Join(strings.Fields(b.String()), " ")
	clean = strings.ReplaceAll(clean, " / ", "/")
	if clean == "" {
		return roleDesconocido
	}
	for code, names := range roleSynonyms {
		for _, n := range names {
			if n == clean {
				return code
			}
		}
	}
	return roleDesconocido
}

/* --------------------------- matriz de pantallas ---------------------- */

// Matriz de acceso a pantallas por rol (Documento Maestro v2.0 §04),
// espejo de ENTITY_ACCESS en permissions.ts. Se usa solo cuando el rol no
// tiene permisos RBAC cargados en roles_permisos.
var (
	allScreens = []string{
		"empresas", "comunidades", "personas", "usuarios", "unidades",
		"roles", "permisos", "roles-permisos", "membresias",
		"relaciones-unidad", "importaciones", "errores-importacion",
		"planes-suscripcion", "caracteristicas", "caracteristicas-planes",
		"suscripciones", "suscripciones-complementos", "facturas-suscripcion",
		"pagos-suscripcion",
		"conceptos-cobro", "tarifas", "cuentas-receptoras",
		"emisiones-periodos", "cargos", "ajustes-de-cargos", "pagos",
		"asignaciones-pagos", "pagos-eventos", "creditos-unidades",
		"visitantes", "invitaciones", "credenciales-qr", "cupos-invitaciones",
		"movimientos-cupos", "puntos-acceso", "dispositivos-acceso",
		"guardias-puntos-acceso", "sesiones-dispositivos", "eventos-de-acceso",
		"media-acceso",
		"documentos", "adjuntos", "permisos-documentos", "tickets",
		"tickets-eventos", "adjuntos-tickets",
		"auditorias-eventos",
		"plantillas-notificacion", "notificaciones", "deliveries-notificaciones",
		"consentimientos-notificaciones",
	}
	saasScreens = []string{
		"empresas", "planes-suscripcion", "caracteristicas",
		"caracteristicas-planes", "suscripciones", "suscripciones-complementos",
		"facturas-suscripcion", "pagos-suscripcion",
	}
	cobranzasScreens = []string{
		"conceptos-cobro", "tarifas", "cuentas-receptoras",
		"emisiones-periodos", "cargos", "ajustes-de-cargos", "pagos",
		"asignaciones-pagos", "pagos-eventos", "creditos-unidades",
	}
	comunicacionesScreens = []string{
		"plantillas-notificacion", "notificaciones", "deliveries-notificaciones",
		"consentimientos-notificaciones",
	}
	residenteBillingScreens = []string{"cargos", "pagos"}
	residenteAccessScreens  = []string{"invitaciones", "credenciales-qr", "cupos-invitaciones"}
	residenteSoporteScreens = []string{
		"documentos", "adjuntos", "permisos-documentos", "tickets", "adjuntos-tickets",
	}
	guardiaScreens = []string{"puntos-acceso", "sesiones-dispositivos", "eventos-de-acceso"}
)

func screensWithoutSaas() []string {
	out := make([]string, 0, len(allScreens))
	for _, s := range allScreens {
		if !containsString(saasScreens, s) {
			out = append(out, s)
		}
	}
	return out
}

var screenAccess = map[roleCode][]string{
	roleSuperadmin: append(append([]string{}, saasScreens...),
		"puntos-acceso", "dispositivos-acceso", "guardias-puntos-acceso",
		"sesiones-dispositivos", "auditorias-eventos"),
	roleAdministrador: screensWithoutSaas(),
	roleTesoreria:     append(append([]string{}, cobranzasScreens...), comunicacionesScreens...),
	roleDirectiva:     {},
	rolePropietario: concat(residenteBillingScreens,
		residenteAccessScreens, residenteSoporteScreens),
	roleInquilino: concat(residenteBillingScreens,
		residenteAccessScreens, residenteSoporteScreens),
	roleGuardia: guardiaScreens,
	// roleDesconocido sin entrada: sin acceso (defensa por defecto).
}

func concat(lists ...[]string) []string {
	var out []string
	for _, l := range lists {
		out = append(out, l...)
	}
	return out
}

func containsString(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}

// contextReadEntities son entidades que el portal residente necesita leer
// para completar los desplegables del formulario de invitaciones (unidad,
// visitante y su propia relacion con la unidad). Se autorizan solo para los
// roles que pueden abrir el portal de invitaciones y siempre limitadas a sus
// comunidades.
var contextReadEntities = map[string]bool{
	"unidades":          true,
	"visitantes":        true,
	"relaciones-unidad": true,
}

/* --------------------------- contexto del actor ------------------------ */

type membership struct {
	communityID int64
	role        roleCode
	perms       []string
}

type accessContext struct {
	actorID     int64
	personaID   int64
	empresas    []int64
	memberships []membership
}

var errActorNotFound = errors.New("authenticated user is not linked to an ALIQUO account")

// loadAccessContext resuelve el usuario autenticado, sus membresias vigentes
// (rol por comunidad) y los permisos RBAC activos de esos roles.
func loadAccessContext(ctx context.Context, db *sql.DB, email string) (*accessContext, error) {
	ac := &accessContext{}
	var empresaID int64
	err := db.QueryRowContext(
		ctx,
		"SELECT usuario_id, empresa_id, persona_id FROM usuarios WHERE lower(email) = lower($1) LIMIT 1",
		email,
	).Scan(&ac.actorID, &empresaID, &ac.personaID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errActorNotFound
		}
		return nil, err
	}
	ac.empresas = []int64{empresaID}

	rows, err := db.QueryContext(ctx, `
		SELECT m.comunidad_id, r.nombre, p.nombre
		FROM membresias m
		JOIN roles r ON r.rol_id = m.rol_id
		LEFT JOIN roles_permisos rp ON rp.rol_id = r.rol_id AND lower(rp.estado) = 'activo'
		LEFT JOIN permisos p ON p.permiso_id = rp.permiso_id AND lower(p.estado) = 'activo'
		WHERE m.usuario_id = $1
		  AND lower(m.estado) = 'activo'
		  AND lower(r.estado) = 'activo'
		  AND m.vigente_desde <= now()
		  AND (m.vigente_hasta IS NULL OR m.vigente_hasta >= now())
		ORDER BY m.comunidad_id, r.nombre`, ac.actorID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	index := map[string]int{}
	for rows.Next() {
		var communityID int64
		var roleName string
		var perm sql.NullString
		if err := rows.Scan(&communityID, &roleName, &perm); err != nil {
			return nil, err
		}
		role := normalizeRoleName(roleName)
		key := fmt.Sprintf("%d:%s", communityID, role)
		if i, ok := index[key]; ok {
			if perm.Valid && perm.String != "" {
				ac.memberships[i].perms = append(ac.memberships[i].perms, perm.String)
			}
			continue
		}
		index[key] = len(ac.memberships)
		m := membership{communityID: communityID, role: role}
		if perm.Valid && perm.String != "" {
			m.perms = []string{perm.String}
		}
		ac.memberships = append(ac.memberships, m)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Empresas del actor: la propia mas las de sus comunidades. Acota el
	// directorio de usuarios/personas al tenant del actor.
	empresasRows, err := db.QueryContext(ctx, `
		SELECT DISTINCT c.empresa_id
		FROM comunidades c
		JOIN membresias m ON m.comunidad_id = c.comunidad_id
		WHERE m.usuario_id = $1
		  AND lower(m.estado) = 'activo'
		  AND m.vigente_desde <= now()
		  AND (m.vigente_hasta IS NULL OR m.vigente_hasta >= now())`, ac.actorID)
	if err != nil {
		return nil, err
	}
	defer empresasRows.Close()
	seen := map[int64]bool{empresaID: true}
	for empresasRows.Next() {
		var id int64
		if err := empresasRows.Scan(&id); err != nil {
			return nil, err
		}
		if !seen[id] {
			seen[id] = true
			ac.empresas = append(ac.empresas, id)
		}
	}
	if err := empresasRows.Err(); err != nil {
		return nil, err
	}
	return ac, nil
}

/* ------------------------------- reglas -------------------------------- */

// allows: los permisos RBAC del rol mandan si existen; si el rol no tiene
// ninguno cargado se usa la matriz del Documento Maestro (mismo criterio que
// canAccessEntity del frontend).
func (ac *accessContext) allows(role roleCode, slug, action string) bool {
	if ac == nil {
		return true // sesion sin autorizar (JWT_SECRET no definido)
	}
	if role == roleDesconocido {
		return false
	}
	var perms []string
	for _, m := range ac.memberships {
		if m.role == role {
			perms = append(perms, m.perms...)
		}
	}
	if len(perms) > 0 {
		want := slug + ":" + action
		for _, p := range perms {
			if p == want {
				return true
			}
		}
		return false
	}
	for _, s := range screenAccess[role] {
		if s == slug {
			return true
		}
	}
	return false
}

// can reporta si alguna membresia vigente del actor autoriza la accion.
func (ac *accessContext) can(slug, action string) bool {
	if ac == nil {
		return true
	}
	for _, m := range ac.memberships {
		if ac.allows(m.role, slug, action) {
			return true
		}
	}
	return false
}

// canIn idem can pero limitado a una comunidad concreta.
func (ac *accessContext) canIn(communityID int64, slug, action string) bool {
	if ac == nil {
		return true
	}
	if ac.isSuperadmin() && ac.allows(roleSuperadmin, slug, action) {
		return true
	}
	for _, m := range ac.memberships {
		if m.communityID == communityID && ac.allows(m.role, slug, action) {
			return true
		}
	}
	return false
}

// communitiesFor devuelve las comunidades donde el rol del actor autoriza la
// accion: es el alcance con el que se filtra cada consulta.
func (ac *accessContext) communitiesFor(slug, action string) []int64 {
	if ac == nil {
		return nil
	}
	seen := map[int64]bool{}
	out := []int64{}
	for _, m := range ac.memberships {
		if ac.allows(m.role, slug, action) && !seen[m.communityID] {
			seen[m.communityID] = true
			out = append(out, m.communityID)
		}
	}
	return out
}

func (ac *accessContext) memberCommunities() []int64 {
	if ac == nil {
		return nil
	}
	seen := map[int64]bool{}
	out := []int64{}
	for _, m := range ac.memberships {
		if !seen[m.communityID] {
			seen[m.communityID] = true
			out = append(out, m.communityID)
		}
	}
	return out
}

// isSuperadmin: el rol de plataforma opera sobre todas las comunidades en
// las pantallas que le corresponden (SaaS y administracion tecnica), pero
// nunca sobre las pantallas que no le estan concedidas.
func (ac *accessContext) isSuperadmin() bool {
	if ac == nil {
		return true
	}
	for _, m := range ac.memberships {
		if m.role == roleSuperadmin {
			return true
		}
	}
	return false
}

func (ac *accessContext) isAdminIn(communityID int64) bool {
	if ac == nil {
		return true
	}
	for _, m := range ac.memberships {
		if m.communityID == communityID && m.role == roleAdministrador {
			return true
		}
	}
	return false
}

func (ac *accessContext) hasRole(role roleCode) bool {
	if ac == nil {
		return true
	}
	for _, m := range ac.memberships {
		if m.role == role {
			return true
		}
	}
	return false
}

/* ------------------------- filtro de filas (SQL) ---------------------- */

// authzScope es el filtro de ambito que se inyecta en el WHERE de la
// operacion. deny significa "el rol no llega a esta entidad": se responde
// vacio (list) o 404 (get/update/delete) sin tocar datos ajenos.
type authzScope struct {
	deny  bool
	conds []func(next int) (string, []any)
}

// fragment arma el WHERE con los placeholders a partir de `next`.
func (sc authzScope) fragment(next int) (string, []any) {
	var parts []string
	var args []any
	for _, cond := range sc.conds {
		s, a := cond(next + len(args))
		parts = append(parts, s)
		args = append(args, a...)
	}
	return strings.Join(parts, " AND "), args
}

func condAny(col string, ids []int64) func(int) (string, []any) {
	return func(next int) (string, []any) {
		return fmt.Sprintf("%s = ANY($%d)", col, next), []any{ids}
	}
}

func condEq(col string, id int64) func(int) (string, []any) {
	return func(next int) (string, []any) {
		return fmt.Sprintf("%s = $%d", col, next), []any{id}
	}
}

// scopeColumn devuelve la columna de ambito comunitario de la entidad.
func scopeColumn(e entity) string {
	if hasField(e, "comunidad_id") {
		return "comunidad_id"
	}
	if e.id == "comunidad_id" { // comunidades: la clave ya es el ambito
		return "comunidad_id"
	}
	return ""
}

func joinIDs(a, b []int64) []int64 {
	seen := map[int64]bool{}
	out := []int64{}
	for _, list := range [][]int64{a, b} {
		for _, id := range list {
			if !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	return out
}

// readScope calcula el filtro de filas para list/get/update/delete.
func readScope(e entity, slug, action string, ac *accessContext) authzScope {
	if ac == nil {
		return authzScope{} // sin sesion autorizada: sin filtro (modo abierto)
	}

	// Directorio de personas y usuarios: no tiene columna de comunidad, se
	// acota a la empresa (tenant) para quien administra el directorio y al
	// propio registro para el resto.
	if slug == "usuarios" || slug == "personas" {
		if ac.can(slug, action) && len(ac.empresas) > 0 {
			return authzScope{conds: []func(int) (string, []any){condAny("empresa_id", ac.empresas)}}
		}
		idCol := "usuario_id"
		if slug == "personas" {
			idCol = "persona_id"
		}
		return authzScope{conds: []func(int) (string, []any){condEq(idCol, ac.actorID)}}
	}

	// Catalogo RBAC: lo necesita cualquier sesion para construir el perfil.
	if slug == "roles" || slug == "permisos" || slug == "roles-permisos" {
		return authzScope{}
	}

	if slug == "empresas" {
		if ac.can(slug, action) {
			return authzScope{}
		}
		return authzScope{conds: []func(int) (string, []any){condAny("empresa_id", ac.empresas)}}
	}

	col := scopeColumn(e)
	if col == "" {
		// Entidades globales (SaaS y catalogos): solo con la pantalla del rol.
		if !ac.can(slug, action) {
			return authzScope{deny: true}
		}
		if slug == "errores-importacion" {
			cids := ac.communitiesFor(slug, action)
			if ac.isSuperadmin() {
				return authzScope{}
			}
			if len(cids) == 0 {
				return authzScope{deny: true}
			}
			return authzScope{conds: []func(int) (string, []any){func(next int) (string, []any) {
				return fmt.Sprintf(
					"importacion_id IN (SELECT importacion_id FROM importaciones WHERE comunidad_id = ANY($%d))",
					next,
				), []any{cids}
			}}}
		}
		return authzScope{}
	}

	// Entidades por comunidad.
	if ac.isSuperadmin() && ac.can(slug, action) {
		return authzScope{}
	}
	cids := ac.communitiesFor(slug, action)

	// Contexto del portal de invitaciones (desplegables del formulario).
	if len(cids) == 0 && contextReadEntities[slug] {
		cids = ac.communitiesFor("invitaciones", "read")
		if slug == "unidades" {
			// Cobranza necesita las unidades como opciones de cargo/pago, aunque
			// el rol no tenga acceso a la pantalla de administracion de unidades.
			cids = joinIDs(
				joinIDs(cids, ac.communitiesFor("cargos", "read")),
				ac.communitiesFor("pagos", "read"),
			)
		}
	}

	switch slug {
	case "comunidades":
		// El perfil necesita siempre sus propias comunidades.
		cids = joinIDs(cids, ac.memberCommunities())
	case "membresias":
		// Cualquier sesion ve sus propias membresias (arranque del perfil);
		// el administrador ademas ve las de sus comunidades.
		if len(cids) == 0 {
			return authzScope{conds: []func(int) (string, []any){condEq("usuario_id", ac.actorID)}}
		}
		return authzScope{conds: []func(int) (string, []any){func(next int) (string, []any) {
			return fmt.Sprintf("(%s = ANY($%d) OR usuario_id = $%d)", col, next, next+1),
				[]any{cids, ac.actorID}
		}}}
	case "relaciones-unidad":
		// Sin la pantalla, el residente solo ve su propia relacion con la
		// unidad (le basta para firmar sus invitaciones).
		if !ac.can(slug, action) {
			if len(cids) == 0 {
				return authzScope{deny: true}
			}
			return authzScope{conds: []func(int) (string, []any){
				condAny(col, cids),
				condEq("persona_id", ac.personaID),
			}}
		}
	}

	if len(cids) == 0 {
		return authzScope{deny: true}
	}
	return authzScope{conds: []func(int) (string, []any){condAny(col, cids)}}
}

// checkCreateScope valida el ambito de una alta antes de insertar.
func checkCreateScope(e entity, slug string, values map[string]any, ac *accessContext) error {
	if ac == nil {
		return nil
	}
	if !ac.can(slug, "create") {
		return errForbidden
	}
	if col := scopeColumn(e); col != "" {
		raw, ok := values[col]
		if !ok {
			return nil // la columna obligatoria la rechaza la base
		}
		cid, ok := asInt64(raw)
		if !ok {
			return errForbidden
		}
		if !ac.canIn(cid, slug, "create") {
			return errForbiddenCommunity
		}
		return nil
	}
	if slug == "usuarios" || slug == "personas" {
		if raw, ok := values["empresa_id"]; ok && !ac.isSuperadmin() {
			empresaID, ok := asInt64(raw)
			if !ok || !containsInt64(ac.empresas, empresaID) {
				return errForbidden
			}
		}
	}
	return nil
}

var (
	errForbidden          = errors.New("forbidden")
	errForbiddenCommunity = errors.New("forbidden community")
)

func containsInt64(list []int64, id int64) bool {
	for _, v := range list {
		if v == id {
			return true
		}
	}
	return false
}

// asInt64 convierte un valor JSON a entero (los ids llegan como float64).
func asInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case float64:
		return int64(n), true
	case float32:
		return int64(n), true
	case int:
		return int64(n), true
	case int64:
		return n, true
	case string:
		var id int64
		if _, err := fmt.Sscanf(strings.TrimSpace(n), "%d", &id); err == nil {
			return id, true
		}
	}
	return 0, false
}

/* ----------------------- acceso al contexto por peticion --------------- */

// accessFor resuelve el contexto de autorizacion de la peticion. Devuelve
// (nil, true) cuando la sesion esta deshabilitada (JWT_SECRET sin definir):
// en ese caso no se aplica autorizacion, igual que el resto de la API.
func (h *handlers) accessFor(c *gin.Context) (*accessContext, bool) {
	if c.GetBool("auth.disabled") {
		return nil, true
	}
	email := strings.TrimSpace(c.GetString("auth.email"))
	if email == "" {
		writeError(c, http.StatusUnauthorized, "unauthorized", "authentication required")
		return nil, false
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return nil, false
	}
	ac, err := loadAccessContext(c.Request.Context(), h.db, email)
	if err != nil {
		if errors.Is(err, errActorNotFound) {
			writeError(c, http.StatusForbidden, "actor_not_found",
				"authenticated user is not linked to an ALIQUO account")
			return nil, false
		}
		h.fail(c, "load access context", err)
		return nil, false
	}
	return ac, true
}

/* --------------------- creacion de invitaciones ----------------------- */

// authorizeInvitationCreate complementa el alta generica de invitaciones
// (Documento Maestro §08.A): en el servidor debe comprobarse que el emisor
// es el usuario autenticado (o un administrador de la comunidad), que la
// unidad pertenece a la comunidad indicada y que existe una relacion
// unidad-persona vigente con puede_invitar = true.
//
// Devuelve false si ya se escribio la respuesta de error.
func (h *handlers) authorizeInvitationCreate(c *gin.Context, values map[string]any, ac *accessContext) bool {
	if ac == nil {
		return true // modo abierto (sin JWT_SECRET)
	}
	communityID, ok := asInt64(values["comunidad_id"])
	if !ok {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "comunidad_id is required")
		return false
	}
	isAdmin := ac.isAdminIn(communityID)

	if issuer, ok := asInt64(values["usuario_id"]); ok && issuer != ac.actorID && !isAdmin {
		writeError(c, http.StatusForbidden, "forbidden",
			"an invitation can only be created for the authenticated user")
		return false
	}

	unitID, ok := asInt64(values["unidad_id"])
	if !ok {
		writeError(c, http.StatusUnprocessableEntity, "validation_error", "unidad_id is required")
		return false
	}
	var unitCommunity int64
	err := h.db.QueryRowContext(
		c.Request.Context(),
		"SELECT comunidad_id FROM unidades WHERE unidad_id = $1",
		unitID,
	).Scan(&unitCommunity)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(c, http.StatusUnprocessableEntity, "validation_error",
				"the unit does not exist")
			return false
		}
		h.fail(c, "authorize invitation: load unit", err)
		return false
	}
	if unitCommunity != communityID {
		writeError(c, http.StatusUnprocessableEntity, "validation_error",
			"the unit does not belong to the community")
		return false
	}

	// El administrador de la comunidad gestiona el acceso de su comunidad.
	if isAdmin {
		return true
	}
	if ac.personaID == 0 {
		writeError(c, http.StatusForbidden, "invite_relationship_required",
			"the authenticated user has no person record linked")
		return false
	}

	var relacionID int64
	err = h.db.QueryRowContext(c.Request.Context(), `
		SELECT relacion_unidad_id
		FROM relaciones_unidad
		WHERE persona_id = $1
		  AND unidad_id = $2
		  AND comunidad_id = $3
		  AND lower(estado) = 'activo'
		  AND (fecha_inicio IS NULL OR fecha_inicio <= now())
		  AND (fecha_fin IS NULL OR fecha_fin >= now())
		  AND puede_invitar = true
		LIMIT 1`,
		ac.personaID, unitID, communityID,
	).Scan(&relacionID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(c, http.StatusForbidden, "invite_relationship_required",
				"an active relationship with invite permission is required for this unit")
			return false
		}
		h.fail(c, "authorize invitation: load relationship", err)
		return false
	}

	if raw, ok := values["relacion_unidad_id"]; ok && raw != nil {
		if provided, ok := asInt64(raw); ok && provided != relacionID {
			writeError(c, http.StatusForbidden, "invite_relationship_required",
				"relacion_unidad_id does not match the authenticated relationship")
			return false
		}
	}
	return true
}

/* --------------------------- emision de QR ---------------------------- */

// authorizeQRShare decide quien puede emitir el QR de una invitacion: su
// emisor, un administrador de la comunidad o un residente con relacion
// vigente y permiso de invitar en la unidad de la invitacion. Antes del
// cambio cualquier usuario autenticado podia emitir un pase conociendo el
// id (P0).
//
// Devuelve false si ya se escribio la respuesta de error.
func (h *handlers) authorizeQRShare(
	c *gin.Context,
	ac *accessContext,
	comunidadID, emisorID, unidadID int64,
) bool {
	if ac == nil {
		return true // modo abierto (sin JWT_SECRET)
	}
	if emisorID == ac.actorID {
		return true
	}
	if ac.isAdminIn(comunidadID) {
		return true
	}
	if ac.personaID == 0 || unidadID == 0 {
		writeError(c, http.StatusForbidden, "forbidden",
			"only the issuer or a community administrator may share this pass")
		return false
	}
	var relacionID int64
	err := h.db.QueryRowContext(c.Request.Context(), `
		SELECT relacion_unidad_id
		FROM relaciones_unidad
		WHERE persona_id = $1
		  AND unidad_id = $2
		  AND comunidad_id = $3
		  AND lower(estado) = 'activo'
		  AND (fecha_inicio IS NULL OR fecha_inicio <= now())
		  AND (fecha_fin IS NULL OR fecha_fin >= now())
		  AND puede_invitar = true
		LIMIT 1`,
		ac.personaID, unidadID, comunidadID,
	).Scan(&relacionID)
	if err == nil {
		return true
	}
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusForbidden, "forbidden",
			"only the issuer, a community administrator or a resident with invite permission may share this pass")
		return false
	}
	h.fail(c, "authorize qr share", err)
	return false
}
