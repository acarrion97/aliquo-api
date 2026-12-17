-- Catalogo base de roles y permisos RBAC (Documento Maestro v2.0, seccion 04).
-- Las tablas roles/permisos se comparten; las membresias asignan el rol por comunidad.
-- Los nombres de permisos son <pantalla>:<accion> y se consumen tambien en el frontend.

ALTER TABLE roles ALTER COLUMN nombre TYPE VARCHAR(100);
ALTER TABLE permisos ALTER COLUMN nombre TYPE VARCHAR(100);

WITH roles_seed(nombre, aliases) AS (
    VALUES
        ('Superadmin ALIQUO', ARRAY['superadmin', 'superadmin aliquo', 'super admin', 'super administrador', 'superadministrador']),
        ('Administrador', ARRAY['administrador', 'administrador de comunidad', 'admin', 'administracion', 'administración', 'gestor']),
        ('Tesoreria', ARRAY['tesoreria', 'tesorería', 'tesorero', 'treasury']),
        ('Directiva', ARRAY['directiva', 'directivo', 'comite directivo', 'comité directivo', 'comite', 'comité', 'board']),
        ('Propietario', ARRAY['propietario', 'dueno', 'dueño', 'owner']),
        ('Inquilino/Residente', ARRAY['inquilino', 'residente', 'inquilino/residente', 'tenant']),
        ('Guardia', ARRAY['guardia', 'vigilante', 'seguridad', 'garita', 'guard'])
)
INSERT INTO roles (nombre, estado)
SELECT seed.nombre, 'activo'
FROM roles_seed AS seed
WHERE NOT EXISTS (
    SELECT 1
    FROM roles r
    WHERE lower(trim(r.nombre)) = ANY(seed.aliases)
);

WITH pantallas(slug) AS (
    VALUES
        ('dashboard'),
        ('empresas'), ('comunidades'), ('personas'), ('usuarios'), ('unidades'),
        ('roles'), ('permisos'), ('roles-permisos'), ('membresias'),
        ('relaciones-unidad'), ('importaciones'), ('errores-importacion'),
        ('planes-suscripcion'), ('caracteristicas'), ('caracteristicas-planes'),
        ('suscripciones'), ('suscripciones-complementos'), ('facturas-suscripcion'),
        ('pagos-suscripcion'),
        ('conceptos-cobro'), ('tarifas'), ('cuentas-receptoras'),
        ('emisiones-periodos'), ('cargos'), ('ajustes-de-cargos'), ('pagos'),
        ('asignaciones-pagos'), ('pagos-eventos'), ('creditos-unidades'),
        ('visitantes'), ('invitaciones'), ('credenciales-qr'), ('cupos-invitaciones'),
        ('movimientos-cupos'), ('puntos-acceso'), ('dispositivos-acceso'),
        ('guardias-puntos-acceso'), ('sesiones-dispositivos'), ('eventos-de-acceso'),
        ('media-acceso'),
        ('documentos'), ('adjuntos'), ('permisos-documentos'), ('tickets'),
        ('tickets-eventos'), ('adjuntos-tickets'), ('auditorias-eventos'),
        ('plantillas-notificacion'), ('notificaciones'), ('deliveries-notificaciones'),
        ('consentimientos-notificaciones')
),
acciones(accion) AS (
    VALUES ('read'), ('create'), ('update'), ('delete')
),
catalogo AS (
    SELECT pantallas.slug || ':' || acciones.accion AS nombre
    FROM pantallas CROSS JOIN acciones
)
INSERT INTO permisos (nombre, estado)
SELECT catalogo.nombre, 'activo'
FROM catalogo
WHERE NOT EXISTS (
    SELECT 1 FROM permisos p
    WHERE p.nombre = catalogo.nombre
);

WITH role_aliases(role_name, aliases) AS (
    VALUES
        ('Superadmin ALIQUO', ARRAY['superadmin', 'superadmin aliquo', 'super admin', 'super administrador', 'superadministrador']),
        ('Administrador', ARRAY['administrador', 'administrador de comunidad', 'admin', 'administracion', 'administración', 'gestor']),
        ('Tesoreria', ARRAY['tesoreria', 'tesorería', 'tesorero', 'treasury']),
        ('Directiva', ARRAY['directiva', 'directivo', 'comite directivo', 'comité directivo', 'comite', 'comité', 'board']),
        ('Propietario', ARRAY['propietario', 'dueno', 'dueño', 'owner']),
        ('Inquilino/Residente', ARRAY['inquilino', 'residente', 'inquilino/residente', 'tenant']),
        ('Guardia', ARRAY['guardia', 'vigilante', 'seguridad', 'garita', 'guard'])
),
pantallas_admin(slug) AS (
    VALUES
        ('dashboard'),
        ('comunidades'), ('personas'), ('usuarios'), ('unidades'), ('roles'),
        ('permisos'), ('roles-permisos'), ('membresias'), ('relaciones-unidad'),
        ('importaciones'), ('errores-importacion'),
        ('conceptos-cobro'), ('tarifas'), ('cuentas-receptoras'),
        ('emisiones-periodos'), ('cargos'), ('ajustes-de-cargos'), ('pagos'),
        ('asignaciones-pagos'), ('pagos-eventos'), ('creditos-unidades'),
        ('visitantes'), ('invitaciones'), ('credenciales-qr'), ('cupos-invitaciones'),
        ('movimientos-cupos'), ('puntos-acceso'), ('dispositivos-acceso'),
        ('guardias-puntos-acceso'), ('sesiones-dispositivos'), ('eventos-de-acceso'),
        ('media-acceso'),
        ('documentos'), ('adjuntos'), ('permisos-documentos'), ('tickets'),
        ('tickets-eventos'), ('adjuntos-tickets'), ('auditorias-eventos'),
        ('plantillas-notificacion'), ('notificaciones'), ('deliveries-notificaciones'),
        ('consentimientos-notificaciones')
),
pantallas_superadmin(slug) AS (
    VALUES
        ('dashboard'), ('empresas'), ('planes-suscripcion'), ('caracteristicas'),
        ('caracteristicas-planes'), ('suscripciones'), ('suscripciones-complementos'),
        ('facturas-suscripcion'), ('pagos-suscripcion'), ('puntos-acceso'),
        ('dispositivos-acceso'), ('guardias-puntos-acceso'), ('sesiones-dispositivos'),
        ('auditorias-eventos'), ('roles'), ('permisos'), ('roles-permisos')
),
pantallas_tesoreria(slug) AS (
    VALUES
        ('dashboard'), ('conceptos-cobro'), ('tarifas'), ('cuentas-receptoras'),
        ('emisiones-periodos'), ('cargos'), ('ajustes-de-cargos'), ('pagos'),
        ('asignaciones-pagos'), ('pagos-eventos'), ('creditos-unidades'),
        ('plantillas-notificacion'), ('notificaciones'), ('deliveries-notificaciones'),
        ('consentimientos-notificaciones')
),
pantallas_residente(slug) AS (
    VALUES
        ('dashboard'), ('cargos'), ('pagos'), ('invitaciones'), ('credenciales-qr'),
        ('cupos-invitaciones'), ('documentos'), ('adjuntos'), ('permisos-documentos'),
        ('tickets'), ('adjuntos-tickets')
),
pantallas_guardia(slug) AS (
    VALUES ('dashboard'), ('puntos-acceso'), ('sesiones-dispositivos'), ('eventos-de-acceso')
),
pantallas_por_rol(rol, slug) AS (
    SELECT 'Administrador', slug FROM pantallas_admin
    UNION ALL SELECT 'Superadmin ALIQUO', slug FROM pantallas_superadmin
    UNION ALL SELECT 'Tesoreria', slug FROM pantallas_tesoreria
    UNION ALL SELECT 'Propietario', slug FROM pantallas_residente
    UNION ALL SELECT 'Inquilino/Residente', slug FROM pantallas_residente
    UNION ALL SELECT 'Guardia', slug FROM pantallas_guardia
    UNION ALL SELECT 'Directiva', 'dashboard'
),
acciones_por_rol(rol, slug, accion) AS (
    SELECT rol, slug, 'read' FROM pantallas_por_rol
    UNION ALL
    SELECT rol, slug, 'create'
    FROM pantallas_por_rol
    WHERE
        (rol = 'Administrador')
        OR (rol = 'Superadmin ALIQUO' AND slug IN (
            'empresas', 'planes-suscripcion', 'caracteristicas',
            'caracteristicas-planes', 'suscripciones', 'suscripciones-complementos',
            'puntos-acceso', 'dispositivos-acceso', 'guardias-puntos-acceso',
            'roles', 'permisos', 'roles-permisos'
        ))
        OR (rol = 'Tesoreria' AND slug <> 'dashboard')
        OR (rol IN ('Propietario', 'Inquilino/Residente') AND slug IN ('pagos', 'invitaciones', 'tickets'))
        OR (rol = 'Guardia' AND slug = 'eventos-de-acceso')
    UNION ALL
    SELECT rol, slug, 'update'
    FROM pantallas_por_rol
    WHERE
        (rol = 'Administrador' AND slug NOT IN (
            'pagos-eventos', 'movimientos-cupos', 'eventos-de-acceso',
            'auditorias-eventos', 'tickets-eventos', 'deliveries-notificaciones',
            'sesiones-dispositivos'
        ))
        OR (rol = 'Superadmin ALIQUO' AND slug IN (
            'empresas', 'planes-suscripcion', 'caracteristicas',
            'caracteristicas-planes', 'suscripciones', 'suscripciones-complementos',
            'puntos-acceso', 'dispositivos-acceso', 'guardias-puntos-acceso',
            'roles', 'permisos', 'roles-permisos'
        ))
        OR (rol = 'Tesoreria' AND slug IN (
            'conceptos-cobro', 'tarifas', 'cuentas-receptoras', 'emisiones-periodos',
            'cargos', 'ajustes-de-cargos', 'pagos', 'asignaciones-pagos',
            'creditos-unidades'
        ))
        OR (rol IN ('Propietario', 'Inquilino/Residente') AND slug = 'invitaciones')
),
acciones_delete(rol, slug, accion) AS (
    SELECT 'Administrador', slug, 'delete'
    FROM (VALUES
        ('personas'), ('usuarios'), ('roles'), ('permisos'), ('roles-permisos'),
        ('unidades'), ('relaciones-unidad'), ('importaciones'), ('tarifas'),
        ('conceptos-cobro'), ('cuentas-receptoras'), ('puntos-acceso'),
        ('dispositivos-acceso'), ('guardias-puntos-acceso'), ('invitaciones'),
        ('visitantes'), ('documentos'), ('tickets'), ('plantillas-notificacion')
    ) AS eliminables(slug)
),
grants AS (
    SELECT rol, slug, accion FROM acciones_por_rol
    UNION ALL
    SELECT rol, slug, accion FROM acciones_delete
)
INSERT INTO roles_permisos (rol_id, permiso_id, estado)
SELECT r.rol_id, p.permiso_id, 'activo'
FROM grants g
JOIN role_aliases ra ON ra.role_name = g.rol
JOIN roles r ON lower(trim(r.nombre)) = ANY(ra.aliases)
JOIN permisos p ON p.nombre = g.slug || ':' || g.accion
WHERE NOT EXISTS (
    SELECT 1
    FROM roles_permisos rp
    WHERE rp.rol_id = r.rol_id
      AND rp.permiso_id = p.permiso_id
      AND rp.estado = 'activo'
);
