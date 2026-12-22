package api

import "testing"

// buildContext arma un contexto de autorizacion a mano para probar la
// politica sin tocar la base.
func buildContext(actorID, personaID int64, empresas []int64, members ...membership) *accessContext {
	return &accessContext{
		actorID:     actorID,
		personaID:   personaID,
		empresas:    empresas,
		memberships: members,
	}
}

// residentContext: usuario 5, persona 7, empresa 1, residente (con permisos
// RBAC) de la comunidad 1.
func residentContext() *accessContext {
	return buildContext(5, 7, []int64{1}, membership{
		communityID: 1,
		role:        roleInquilino,
		perms: []string{
			"cargos:read", "pagos:read", "pagos:create",
			"invitaciones:read", "invitaciones:create", "invitaciones:update",
			"credenciales-qr:read",
		},
	})
}

func TestNormalizeRoleName(t *testing.T) {
	cases := map[string]roleCode{
		"Tesorería":           roleTesoreria,
		"tesorero":            roleTesoreria,
		"Administrador":       roleAdministrador,
		"  administración ":   roleAdministrador,
		"Inquilino/Residente": roleInquilino,
		"residente":           roleInquilino,
		"Superadmin ALIQUO":   roleSuperadmin,
		"Guardia":             roleGuardia,
		"vigilante":           roleGuardia,
		"Rol inventado":       roleDesconocido,
		"":                    roleDesconocido,
		"Directiva":           roleDirectiva,
		"Propietario":         rolePropietario,
	}
	for input, want := range cases {
		if got := normalizeRoleName(input); got != want {
			t.Errorf("normalizeRoleName(%q) = %q, want %q", input, got, want)
		}
	}
}

// Los permisos RBAC del rol mandan sobre la matriz: un rol sin pantalla en
// la matriz pero con permiso en roles_permisos no queda bloqueado, y al
// revés.
func TestRoleAllowsPrefersRBACPermissionsOverMatrix(t *testing.T) {
	ac := buildContext(1, 1, []int64{1},
		membership{communityID: 1, role: roleDirectiva, perms: []string{"cargos:read"}},
		membership{communityID: 2, role: roleGuardia, perms: []string{}},
	)

	if !ac.allows(roleDirectiva, "cargos", "read") {
		t.Error("expected RBAC grant cargos:read to allow directiva")
	}
	if ac.allows(roleDirectiva, "pagos", "read") {
		t.Error("expected directiva without pagos:read to be denied")
	}
	// Sin permisos cargados -> matriz del Documento Maestro.
	if !ac.allows(roleGuardia, "eventos-de-acceso", "read") {
		t.Error("expected matrix to grant guardia eventos-de-acceso")
	}
	if ac.allows(roleGuardia, "pagos", "read") {
		t.Error("expected matrix to deny guardia pagos")
	}
	if ac.allows(roleDesconocido, "cargos", "read") {
		t.Error("unknown role must never get access")
	}
}

func TestReadScopeFiltersCommunityRows(t *testing.T) {
	ac := residentContext()
	e := entities["cargos"]

	scope := readScope(e, "cargos", "read", ac)
	if scope.deny {
		t.Fatal("resident must be able to read cargos of their community")
	}
	where, args := scope.fragment(1)
	if where != "comunidad_id = ANY($1)" {
		t.Fatalf("unexpected WHERE: %q", where)
	}
	if len(args) != 1 {
		t.Fatalf("expected 1 arg, got %d", len(args))
	}
	ids, ok := args[0].([]int64)
	if !ok || len(ids) != 1 || ids[0] != 1 {
		t.Fatalf("expected only community 1, got %#v", args[0])
	}
}

// Una pantalla que el rol no tiene no llega a consultar la tabla.
func TestReadScopeDeniesEntityOutsideRoleScreens(t *testing.T) {
	ac := residentContext()
	for _, slug := range []string{"cuentas-receptoras", "tarifas", "eventos-de-acceso"} {
		scope := readScope(entities[slug], slug, "read", ac)
		if !scope.deny {
			t.Errorf("%s: expected deny for resident", slug)
		}
	}
}

// Superadmin: administracion tecnica en todas las comunidades, pero nunca
// datos operativos (cobranzas, invitaciones, visitantes).
func TestReadScopeSuperadminIsSeparatedFromOperationalData(t *testing.T) {
	ac := buildContext(1, 1, []int64{1}, membership{
		communityID: 1,
		role:        roleSuperadmin,
		perms: []string{
			"empresas:read", "auditorias-eventos:read", "sesiones-dispositivos:read",
		},
	})

	if scope := readScope(entities["auditorias-eventos"], "auditorias-eventos", "read", ac); scope.deny {
		t.Error("superadmin must read the audit log")
	} else if where, _ := scope.fragment(1); where != "" {
		t.Errorf("superadmin audit log must not be community filtered, got %q", where)
	}
	if scope := readScope(entities["pagos"], "pagos", "read", ac); !scope.deny {
		t.Error("superadmin must not read community payments")
	}
	if scope := readScope(entities["invitaciones"], "invitaciones", "read", ac); !scope.deny {
		t.Error("superadmin must not read invitations")
	}
}

// El directorio de usuarios/personas: el administrador ve su empresa; el
// resto solo su propio registro (ademas de arrancar el perfil).
func TestReadScopeDirectoryIsLimited(t *testing.T) {
	resident := residentContext()
	scope := readScope(entities["usuarios"], "usuarios", "read", resident)
	where, args := scope.fragment(1)
	if where != "usuario_id = $1" || args[0] != int64(5) {
		t.Fatalf("resident must only see their own user row, got %q %#v", where, args)
	}

	admin := buildContext(9, 9, []int64{4}, membership{
		communityID: 1,
		role:        roleAdministrador,
		perms:       []string{"usuarios:read", "personas:read", "cargos:read"},
	})
	scope = readScope(entities["usuarios"], "usuarios", "read", admin)
	where, args = scope.fragment(1)
	if where != "empresa_id = ANY($1)" {
		t.Fatalf("admin directory must be company scoped, got %q", where)
	}
	if ids := args[0].([]int64); len(ids) != 1 || ids[0] != 4 {
		t.Fatalf("unexpected company scope: %#v", ids)
	}
}

// Arranque del perfil: toda sesion ve sus propias membresias y sus
// comunidades, aunque su rol no tenga esas pantallas.
func TestReadScopeAlwaysExposesOwnProfileRows(t *testing.T) {
	ac := residentContext()

	scope := readScope(entities["membresias"], "membresias", "read", ac)
	where, args := scope.fragment(1)
	if where != "usuario_id = $1" || args[0] != int64(5) {
		t.Fatalf("resident must see their own memberships, got %q %#v", where, args)
	}

	scope = readScope(entities["comunidades"], "comunidades", "read", ac)
	where, args = scope.fragment(1)
	if where != "comunidad_id = ANY($1)" {
		t.Fatalf("resident communities must be scoped, got %q", where)
	}
	if ids := args[0].([]int64); len(ids) != 1 || ids[0] != 1 {
		t.Fatalf("unexpected communities: %#v", ids)
	}
}

// El portal de invitaciones necesita unidad y visitante como contexto del
// formulario: se autorizan solo donde el rol abre el portal.
func TestReadScopeInvitationContextEntities(t *testing.T) {
	ac := residentContext()
	for _, slug := range []string{"unidades", "visitantes"} {
		scope := readScope(entities[slug], slug, "read", ac)
		if scope.deny {
			t.Errorf("%s: expected context read for resident", slug)
			continue
		}
		where, args := scope.fragment(1)
		if where != "comunidad_id = ANY($1)" {
			t.Errorf("%s: expected community filter, got %q", slug, where)
		}
		if ids := args[0].([]int64); len(ids) != 1 || ids[0] != 1 {
			t.Errorf("%s: unexpected scope %#v", slug, ids)
		}
	}

	// Un rol sin portal de invitaciones no recibe ese contexto.
	guard := buildContext(3, 3, []int64{1}, membership{
		communityID: 1,
		role:        roleGuardia,
		perms:       []string{"eventos-de-acceso:read"},
	})
	if scope := readScope(entities["unidades"], "unidades", "read", guard); !scope.deny {
		t.Error("guard must not get the invitation form context")
	}
}

func TestReadScopeDirectivaHasNoEntityAccess(t *testing.T) {
	ac := buildContext(2, 2, []int64{1}, membership{
		communityID: 1,
		role:        roleDirectiva,
		perms:       []string{"dashboard:read"},
	})
	for _, slug := range []string{"cargos", "pagos", "invitaciones", "tarifas"} {
		if scope := readScope(entities[slug], slug, "read", ac); !scope.deny {
			t.Errorf("%s: directiva has no entity access yet (informes pendientes, P1)", slug)
		}
	}
	// Sus propias comunidades siguen visibles: el perfil las necesita para
	// arrancar, y no son datos operativos.
	scope := readScope(entities["comunidades"], "comunidades", "read", ac)
	if scope.deny {
		t.Fatal("directiva must still see their own communities")
	}
	where, args := scope.fragment(1)
	if where != "comunidad_id = ANY($1)" || args[0].([]int64)[0] != 1 {
		t.Fatalf("expected own community only, got %q %#v", where, args)
	}
}

func TestCreateScopeRejectsForeignCommunity(t *testing.T) {
	ac := residentContext()
	values := map[string]any{"comunidad_id": float64(2), "monto": 10.0}

	if err := checkCreateScope(entities["pagos"], "pagos", values, ac); err != errForbiddenCommunity {
		t.Fatalf("foreign community create: expected errForbiddenCommunity, got %v", err)
	}

	values["comunidad_id"] = float64(1)
	if err := checkCreateScope(entities["pagos"], "pagos", values, ac); err != nil {
		t.Fatalf("own community create must be allowed, got %v", err)
	}

	// Sin la pantalla de creacion no se escribe aunque sea su comunidad.
	if err := checkCreateScope(entities["cargos"], "cargos", values, ac); err != errForbidden {
		t.Fatalf("expected errForbidden for cargos:create, got %v", err)
	}
}

func TestCreateScopeLimitsUserDirectoryToCompany(t *testing.T) {
	admin := buildContext(9, 9, []int64{4}, membership{
		communityID: 1,
		role:        roleAdministrador,
		perms:       []string{"personas:create", "usuarios:create"},
	})
	if err := checkCreateScope(entities["personas"], "personas",
		map[string]any{"empresa_id": float64(4)}, admin); err != nil {
		t.Fatalf("own company must be allowed, got %v", err)
	}
	if err := checkCreateScope(entities["personas"], "personas",
		map[string]any{"empresa_id": float64(99)}, admin); err != errForbidden {
		t.Fatalf("foreign company create: expected errForbidden, got %v", err)
	}
}
