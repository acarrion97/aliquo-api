# supabase/

Base de datos y autenticacion de Aliquo en desarrollo local.

## Que hay aqui

```text
supabase/
+-- init/
|   +-- 001-plataforma-base.sql        # esquema del dominio Plataforma Base
|   +-- 002-suscripciones-saas.sql     # esquema del dominio Suscripciones SaaS
|   +-- 003-cobranzas.sql              # esquema del dominio Cobranzas
|   +-- 004-aliquo-access.sql          # esquema del dominio ALIQUO Access
|   +-- 005-documentos-soporte.sql     # esquema del dominio Documentos y soporte
|   +-- 006-auditoria.sql              # esquema del dominio Comunicaciones y auditoria
|   +-- 007-storage-rls.sql            # bucket de archivos y RLS de Supabase Storage
|   +-- 008-planes-2026.sql            # seed del catalogo comercial de planes (PDF 2026)
+-- kong/
|   +-- kong.yml                  # rutas del gateway /auth/v1
+-- README.md
```

## Como funciona

El stack local tiene cuatro servicios definidos en `docker-compose.yml`:

| servicio | imagen | puerto | funcion |
| -------- | ------ | ------ | ------- |
| `db` | `public.ecr.aws/supabase/postgres` | 54325 | PostgreSQL con los roles y esquemas internos de Supabase |
| `auth` | `public.ecr.aws/supabase/gotrue` | 9999 | Supabase Auth (GoTrue) |
| `kong` | `public.ecr.aws/supabase/kong` | 54326 | Gateway que expone `/auth/v1/*` |
| `api` | `aliquo-api:local` | 8080 | API Go de Plataforma Base |

`db` arranca vacia: la imagen de Supabase ejecuta sus `init-scripts/` y
`migrations/` (`migrate.sh`) y crea los roles internos. El esquema de
los dominios vive en `init/001-…` a `init/008-….sql` y es
**idempotente** (`CREATE TABLE IF NOT EXISTS`); los aplica
`container-entrypoint.sh` en cada arranque de la API, asi que no hace
falta regenerar el volumen para actualizarlos.

El frontend (y cualquier cliente) usa el gateway como URL de Supabase:

```text
SUPABASE_URL=http://localhost:54326    # Kong -> GoTrue en /auth/v1
```

> No se monta este directorio sobre `/docker-entrypoint-initdb.d/`: la
> imagen de Supabase ejecuta ahi sus propios `init-scripts/` y
> `migrations/` (`migrate.sh`) y taparlos dejaria la instancia sin los
> roles y permisos internos.

### Contraseña de supabase_auth_admin

La imagen de PostgreSQL de Supabase **no fija la contraseña** del rol
`supabase_auth_admin` (queda `rolpassword NULL`) y con `pg_hba.conf`
en `scram-sha-256` el login remoto de GoTrue falla siempre con
`password authentication failed`. `container-entrypoint.sh` lo revisa
en cada arranque y, **solo si el rol no tiene contraseña**, la fija con
`AUTH_DB_PASSWORD` (por defecto `POSTGRES_PASSWORD`). Si la consulta o
el `ALTER` fallan se avisa por log y se continua, para no romper
arranques con un usuario no superusuario.

## Conectar desde la maquina

```bash
psql postgres://supabase_admin:postgres@127.0.0.1:54325/postgres
```

El puerto se cambia con `SUPABASE_DB_PORT` en `.env`. Por defecto es
`54325` para no chocar con otros proyectos de Supabase locales. El
gateway (`SUPABASE_PORT`, por defecto `54326`) no pide credenciales:
solo enruta.

## En produccion

No se levantan `db`, `auth` ni `kong`. Solo se definen las
credenciales reales:

```bash
DATABASE_URL=postgres://USUARIO:CLAVE@host:5432/base?sslmode=disable
SUPABASE_URL=https://AUTH.DOMINIO      # GoTrue gestionado
JWT_SECRET=CLAVE_SECRETA_DEL_ISSUER
```

Con `DATABASE_URL` definida, el contenedor de la API **no arranca su**
PostgreSQL embebido: espera a la base externa, aplica el esquema y
arranca. La autenticacion no cambia: el cliente obtiene el token de
`SUPABASE_URL` y la API lo valida con `JWT_SECRET`.
