-- Los residentes crean el registro del visitante desde el formulario de
-- invitaciones. La invitacion valida despues la relacion activa con la unidad.
-- El permiso de alta queda limitado por la API a comunidades del usuario.
WITH role_aliases(aliases) AS (
    VALUES (ARRAY[
        'propietario', 'dueno', 'dueño', 'owner',
        'inquilino', 'residente', 'inquilino/residente', 'tenant'
    ])
)
INSERT INTO roles_permisos (rol_id, permiso_id, estado)
SELECT r.rol_id, p.permiso_id, 'activo'
FROM roles r
CROSS JOIN role_aliases ra
JOIN permisos p ON p.nombre = 'visitantes:create'
WHERE lower(trim(r.nombre)) = ANY(ra.aliases)
  AND NOT EXISTS (
      SELECT 1
      FROM roles_permisos rp
      WHERE rp.rol_id = r.rol_id
        AND rp.permiso_id = p.permiso_id
        AND rp.estado = 'activo'
  );
