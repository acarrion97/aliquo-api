# supabase/

Base de datos de Aliquo en desarrollo local.

## Que hay aqui

```text
supabase/
+-- init/
|   +-- 001-plataforma-base.sql   # esquema del dominio Plataforma Base
+-- README.md
```

## Como funciona

El servicio `db` de `docker-compose.yml` usa la imagen oficial de
PostgreSQL de Supabase (`public.ecr.aws/supabase/postgres`). En desarrollo
esa es la unica base: `docker compose up` la levanta, espera a que este
lista y despues arranca la API apuntando a ella mediante `DATABASE_URL`.

El esquema vive en `init/001-plataforma-base.sql` y es **idempotente**
(`CREATE TABLE IF NOT EXISTS`). Lo aplica `container-entrypoint.sh` en cada
arranque de la API, asi que no hace falta regenerar el volumen para
actualizarlo.

> No se monta este directorio sobre `/docker-entrypoint-initdb.d/`: la imagen
> de Supabase ejecuta ahi sus propios `init-scripts/` y `migrations/`
> (`migrate.sh`) y taparlos dejaria la instancia sin los roles y permisos
> internos.

## Conectar desde la maquina

```bash
psql postgres://supabase_admin:postgres@127.0.0.1:54325/postgres
```

El puerto se cambia con `SUPABASE_DB_PORT` en `.env`. Por defecto es
`54325` para no chocar con otros proyectos de Supabase locales.

## En produccion

No se levanta este servicio. Solo se definen las credenciales reales:

```bash
DATABASE_URL=postgres://USUARIO:CLAVE@host:5432/base?sslmode=disable
```

Con esa variable definida, el contenedor de la API **no arranca su**
PostgreSQL embebido: espera a la base externa, aplica el esquema y arranca.
