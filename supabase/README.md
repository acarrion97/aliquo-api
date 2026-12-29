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
|   +-- 009-rbac-seed.sql              # seed idempotente de roles y permisos por pantalla/accion
|   +-- 010-aliquo-access-guard.sql    # garantiza una sola salida por ingreso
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
los dominios y catalogos viven en `init/001-…` a `init/010-….sql` y son
**idempotente** (`CREATE TABLE IF NOT EXISTS`); los aplica
`container-entrypoint.sh` en cada arranque de la API, asi que no hace
falta regenerar el volumen para actualizarlos.

El seed RBAC crea los perfiles de la seccion 04 del Documento Maestro v2.0 y
permisos con el formato `<pantalla>:<accion>` (`read`, `create`, `update`,
`delete`). La interfaz consume los permisos vinculados al rol de la membresia
de la comunidad activa; el seed no sustituye la autorizacion server-side.

### Credenciales de canales de notificación

La pantalla `Comunicaciones → Configuración de canales` guarda credenciales
cifradas por comunidad para correo (cualquier servidor SMTP con `STARTTLS`,
`SSL/TLS` implícito o sin cifrado para red interna), SMS y WhatsApp. Define
`NOTIFICATION_CONFIG_KEY` en el `.env` del API con una clave base64 de 32 bytes
(`openssl rand -base64 32`) y consérvala: si cambia o se pierde, los secretos ya
guardados no se podrán descifrar.

Google Calendar se configura como **servicio global en el `.env` del API**, y
cada **empresa** guarda únicamente su `calendar_id` (compartido entre todas sus
comunidades) en `configuraciones_calendario_empresa`:

- **Service Account (`GOOGLE_SERVICE_ACCOUNT_JSON`)**: JSON completo o en
  base64 de la cuenta de servicio. Sin flujo OAuth; cada empresa comparte su
  calendario con el `client_email` de la cuenta de servicio y guarda su
  `calendar_id`.
- **OAuth 2.0 (`GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`,
  `GOOGLE_OAUTH_REDIRECT_URL`)**: credenciales de la app en Google Cloud
  Console. Cada empresa autoriza su propia cuenta y el `refresh_token` se
  guarda cifrado en `configuraciones_calendario_empresa`.
- **`GOOGLE_CALENDAR_MODE`** (opcional): `service_account` u `oauth`. Si se
  omite y hay un solo método configurado, se usa automáticamente; si ambos
  están presentes, se prioriza `service_account`.

`GOOGLE_OAUTH_REDIRECT_URL` debe coincidir exactamente con el URI autorizado
en Google Cloud Console, y `FRONTEND_URL` define la URL de retorno tras
autorizar.

Los botones de prueba de correo, SMS y WhatsApp realizan un envío real al
destinatario indicado. Google Calendar crea un evento de prueba en el
calendario configurado de la empresa.

El flujo de garita valida los pases en linea, registra cada escaneo y consume
el uso del QR dentro de la misma transaccion que registra el ingreso. Solo una
sesion activa de guardia en un dispositivo/punto asignado puede operar el
flujo; la salida se vincula al ingreso y tiene una restriccion unica.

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
