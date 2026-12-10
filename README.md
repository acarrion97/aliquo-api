# aliquo-api

API REST modular para la plataforma Aliquo, implementada en Go con Gin y PostgreSQL.

## Requisitos

- [Go 1.25+](https://go.dev/dl/) para desarrollo local (opcional si usas solo Docker)
- [Docker](https://docs.docker.com/engine/install/) y Docker Compose

## Inicio rápido con Docker

```bash
cp .env.example .env        # opcional: ajusta puerto, entorno y contraseña
make docker-up              # o: docker compose up --build -d
```

La API queda disponible en `http://localhost:8080`, el gateway de Supabase
(Kong) en `http://localhost:54326` —rutas `/auth/v1/*` y `/storage/v1/*`—
y PostgreSQL en `127.0.0.1:54325`. Supabase Storage (puerto `5000`, backend
de ficheros en el volumen `storage_data`) sirve el bucket `adjuntos` que usa
el front para documentos y adjuntos.

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/api/v1/empresas
psql postgres://supabase_admin:postgres@127.0.0.1:54325/postgres
```

Para ver logs y detener:

```bash
make docker-logs
make docker-down
```

## Desarrollo local

Requiere un PostgreSQL accesible. La configuración se toma de `DATABASE_URL`
o, en su defecto, de las variables `POSTGRES_*` (ver tabla abajo).

En desarrollo con Docker, `docker compose up` levanta el servicio `db`
(PostgreSQL de Supabase) y la API se conecta a él sin tocar nada más.

```bash
make run        # go run ./cmd/api
make test       # go test -race -cover ./...
make build      # binario en ./bin
```

## Endpoints

| Método   | Ruta                    | Descripción                        |
| -------- | ----------------------- | ---------------------------------- |
| `GET`    | `/`                     | Información del servicio           |
| `GET`    | `/healthz`              | Health check (usado por Docker)    |
| `GET`    | `/api/v1/version`       | Versión, commit y fecha de build   |
| `GET`    | `/api/v1/{recurso}`        | Lista recursos                         |
| `POST`   | `/api/v1/{recurso}`        | Crea un recurso                        |
| `GET`    | `/api/v1/{recurso}/{id}`   | Obtiene un recurso                     |
| `PUT`    | `/api/v1/{recurso}/{id}`   | Actualiza un recurso                   |
| `DELETE` | `/api/v1/{recurso}/{id}`   | Elimina un recurso                     |
| `POST`   | `/api/v1/invitaciones/{id}/qr` | Emite el pase QR de la invitación para compartirlo por WhatsApp (devuelve `token` y `url`; solo se guarda el hash SHA-256) |
| `POST`   | `/api/v1/invitaciones/{id}/revocar` | Cancela una invitación vigente e invalida sus credenciales QR activas de forma atómica |
| `POST`   | `/api/v1/pagos/{id}/estado` | Cambia el estado de un pago y registra la transición de forma atómica |
| `GET`    | `/qr/validate?token=…`     | Valida un pase presentado, sin sesión (lectura: no consume usos) |

Los pagos nuevos deben comenzar en `reportado`. La transición requiere un usuario
ALIQUO asociado al correo autenticado; `rechazado` exige motivo. Las transiciones
permitidas son `reportado → en_revision/confirmado/rechazado` y
`en_revision → confirmado/rechazado`. El estado confirmado no aplica
automáticamente el pago a cargos: la asignación contable sigue siendo una
operación independiente. No se permite borrar pagos ni modificar su estado con
el CRUD genérico; las transiciones generan eventos inmutables en `pagos_eventos`
y una entrada de auditoría. La reversión requiere una operación compensatoria
que preserve asignaciones y saldos, por lo que no se ofrece como un cambio de
estado directo.

Las invitaciones nuevas comienzan en `vigente`; no se editan ni eliminan con el
CRUD genérico. Su revocación registra quién la realizó y cuándo, e invalida en
la misma transacción las credenciales QR activas. `pagos-eventos`,
`credenciales-qr` y `eventos-de-acceso` son registros administrados por flujos
del servidor y no aceptan altas directas.

Los recursos habilitados son los 12 de la Plataforma Base (`empresas`,
`comunidades`, `usuarios`, `personas`, `unidades`, `roles`, `permisos`,
`roles-permisos`, `membresias`, `relaciones-unidad`, `importaciones` y
`errores-importacion`), los 7 de Suscripciones SaaS (`planes-suscripcion`,
`caracteristicas`, `caracteristicas-planes`, `suscripciones`,
`suscripciones-complementos`, `facturas-suscripcion` y
`pagos-suscripcion`) y los 10 de Cobranzas (Documento Maestro v2.3,
sección 10.3): `conceptos-cobro`, `tarifas`, `cuentas-receptoras`,
`emisiones-periodos`, `cargos`, `ajustes-de-cargos`, `pagos`,
`creditos-unidades`, `asignaciones-pagos` y `pagos-eventos`) y los 11 de ALIQUO Access (Documento Maestro v2.3,
sección 10.4): `visitantes`, `invitaciones`, `credenciales-qr`,
`eventos-de-acceso`, `movimientos-cupos`, `puntos-acceso`,
`dispositivos-acceso`, `guardias-puntos-acceso`, `sesiones-dispositivos`,
`media-acceso` y `cupos-invitaciones`), los 6 de Documentos y soporte
(Documento Maestro v2.3, sección 10.5): `documentos`, `adjuntos`,
`permisos-documentos`, `tickets`, `tickets-eventos` y `adjuntos-tickets`) y
los 5 de Comunicaciones y auditoría (Documento Maestro v2.3, sección 10.6):
`auditorias-eventos`, `plantillas-notificacion`, `notificaciones`,
`deliveries-notificaciones` y `consentimientos-notificaciones` (51 en total).
Los nombres
de tabla y campos permitidos están definidos por el servidor. Por ejemplo:

```bash
curl -X POST http://localhost:8080/api/v1/empresas \
  -H 'Content-Type: application/json' \
  -d '{"nombre_comercial":"Aliquo","razon_social":"Aliquo S.A.","ruc":"0000000000001"}'
```

`POST` responde `201` con cabecera `Location`; `PUT` responde `200`; `DELETE`
responde `204`. Los errores siguen el formato
`{"error":{"code":"...","message":"..."}}` (`400` payload inválido, `404` no
encontrado, `409` duplicado, `422` validación).

## Variables de entorno

| Variable             | Default       | Descripción                                      |
| -------------------- | ------------- | ------------------------------------------------ |
| `APP_ENV`            | `development` | `production` cambia los logs a formato JSON      |
| `DEBUG`              | `false`       | Activa logs de nivel debug                       |
| `HTTP_PORT`          | `8080`        | Puerto HTTP dentro del contenedor / local        |
| `DATABASE_URL`       | —             | URL completa de PostgreSQL (sobrestablece todo)   |
| `SUPABASE_DB_PORT`   | `54325`       | Puerto del PostgreSQL de Supabase en el host     |
| `SUPABASE_PG_VERSION`| `17.12.0.002` | Tag de la imagen de Supabase                     |
| `CORS_ALLOW_ORIGIN`  | —             | Orígenes CORS permitidos (separados por coma)    |
| `POSTGRES_HOST`      | `127.0.0.1`   | Host de PostgreSQL si no hay `DATABASE_URL`      |
| `PGPORT`             | `5432`        | Puerto de PostgreSQL                             |
| `POSTGRES_USER`      | `supabase_admin` | Usuario de PostgreSQL (compose: Supabase)      |
| `POSTGRES_DB`        | `postgres`    | Base de datos (en compose: `postgres`)            |
| `POSTGRES_PASSWORD`  | —             | Contraseña de PostgreSQL (obligatoria en Docker) |

`docker compose` toma estas variables desde el archivo `.env`.

## Estructura del proyecto

```text
.
├── cmd/api/main.go            # punto de entrada, BD, servidor y graceful shutdown
├── internal/
│   ├── api/                   # rutas (Gin), handlers, middleware y utilidades JSON
│   ├── config/                # carga de configuración desde el entorno
│   ├── model/                 # modelos de dominio (Album, Artist)
│   ├── request/               # payloads de entrada y validación
│   ├── resource/              # representaciones de respuesta (AlbumResource)
│   ├── store/
│   │   ├── postgres.go        # conexión a PostgreSQL (pgx)
│   │   └── orm/               # query builder encadenable tipo Supabase
│   └── version/               # versión inyectada en build con -ldflags
├── container-entrypoint.sh    # esquema + API (Postgres embebido si no hay DATABASE_URL)
├── supabase/
│   ├── init/                       # esquemas idempotentes 001…008:
│   │                               # Plataforma Base, Suscripciones SaaS,
│   │                               # Cobranzas, ALIQUO Access, Documentos,
│   │                               # Auditoría, Comunicaciones y Storage
│   └── README.md                     # cómo funciona la BD de desarrollo
├── Dockerfile                 # build multi-stage (builder + postgres:17-alpine)
├── docker-compose.yml         # servicios db, auth, kong, storage y api
├── Makefile
└── .env.example
```

## Consultas ORM

`internal/store/orm` ofrece una API encadenable inspirada en Supabase. Los filtros y
valores de escritura se envían como parámetros:

```go
client := orm.New(db)
err := client.From("usuarios").
    Select("usuario_id", "nombre_usuario", "email").
    Eq("estado", "activo").
    Order("nombre_usuario", true).
    Limit(10).
    All(ctx, func(rows *sql.Rows) error {
        for rows.Next() {
            var id int64
            var nombre, email string
            if err := rows.Scan(&id, &nombre, &email); err != nil {
                return err
            }
        }
        return rows.Err()
    })
```

Para escritura, `Insert(ctx, values)`, `Eq(...).Update(ctx, values)` y
`Eq(...).Delete(ctx)` devuelven el número de filas afectadas. `Update` y
`Delete` exigen al menos un filtro para evitar cambios accidentales sobre toda
la tabla. Nombres de tabla y columna se validan.

Las consultas personalizadas siguen siendo solo de lectura:
`client.SelectSQL(ctx, query, callback, args...)` acepta una sentencia que
empiece con `SELECT`, sin comentarios ni punto y coma, y se ejecuta en una
transacción de solo lectura.

## Build de la imagen

```bash
make docker-build
# o con metadatos propios:
VERSION=1.0.0 COMMIT=$(git rev-parse --short HEAD) make docker-build
```

El `Dockerfile` compila con `CGO_ENABLED=0`, inyecta la versión con `-ldflags`
y define un `HEALTHCHECK` contra `/healthz`. El binario se ejecuta dentro de la
imagen de PostgreSQL. `container-entrypoint.sh` decide la base de datos:

- **Con `DATABASE_URL`** (producción, o el servicio `db` de compose): espera a
  la base externa, aplica todos los `supabase/init/*.sql` en orden
  (001…008) de forma idempotente y lanza la API. No arranca el
  PostgreSQL embebido.
- **Sin `DATABASE_URL`**: arranca el PostgreSQL embebido en `127.0.0.1`, aplica
  el esquema y lanza la API (modo autónomo).

Ante una señal detiene todos los procesos. Los datos de desarrollo se
conservan en el volumen `supabase_data` de `docker compose`.

## Nombre del módulo

El módulo se llama `github.com/acarrion97/aliquo-api`.
