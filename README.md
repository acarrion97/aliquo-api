# api-golang

API REST de álbumes en Go basada en [Gin](https://gin-gonic.com/) y PostgreSQL,
con la estructura de un proyecto listo para desarrollo local y para ejecutarse
con Docker (PostgreSQL y la API en el mismo contenedor).

## Requisitos

- [Go 1.25+](https://go.dev/dl/) para desarrollo local (opcional si usas solo Docker)
- [Docker](https://docs.docker.com/engine/install/) y Docker Compose

## Inicio rápido con Docker

```bash
cp .env.example .env        # opcional: ajusta puerto, entorno y contraseña
make docker-up              # o: docker compose up --build -d
```

La API queda disponible en `http://localhost:8080`. PostgreSQL inicializa las
tablas y los álbumes de ejemplo la primera vez que se crea el volumen de datos.

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/api/v1/albums
```

Para ver logs y detener:

```bash
make docker-logs
make docker-down
```

## Desarrollo local

Requiere un PostgreSQL accesible. La configuración se toma de `DATABASE_URL`
o, en su defecto, de las variables `POSTGRES_*` (ver tabla abajo).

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
| `GET`    | `/api/v1/albums`        | Lista álbumes (con sus artistas)   |
| `POST`   | `/api/v1/albums`        | Crea un álbum                      |
| `GET`    | `/api/v1/albums/{id}`   | Obtiene un álbum                   |
| `PUT`    | `/api/v1/albums/{id}`   | Reemplaza título, precio y artista |
| `DELETE` | `/api/v1/albums/{id}`   | Elimina un álbum                   |

El cuerpo de creación y actualización usa JSON, por ejemplo:

```bash
curl -X POST http://localhost:8080/api/v1/albums \
  -H 'Content-Type: application/json' \
  -d '{"title":"Blue Train","price":56.99,"artist_id":"1"}'
```

`POST` responde `201` con cabecera `Location` y el álbum con su artista;
`PUT` responde `200`; `DELETE` responde `204`. Los errores siguen el formato
`{"error":{"code":"...","message":"..."}}` (`400` payload inválido, `404` no
encontrado, `409` duplicado, `422` validación).

## Variables de entorno

| Variable             | Default       | Descripción                                      |
| -------------------- | ------------- | ------------------------------------------------ |
| `APP_ENV`            | `development` | `production` cambia los logs a formato JSON      |
| `DEBUG`              | `false`       | Activa logs de nivel debug                       |
| `HTTP_PORT`          | `8080`        | Puerto HTTP dentro del contenedor / local        |
| `DATABASE_URL`       | —             | URL completa de PostgreSQL (sobrestablece todo)   |
| `POSTGRES_HOST`      | `127.0.0.1`   | Host de PostgreSQL si no hay `DATABASE_URL`      |
| `PGPORT`             | `5432`        | Puerto de PostgreSQL                             |
| `POSTGRES_USER`      | `postgres`    | Usuario de PostgreSQL (en compose: `albums`)     |
| `POSTGRES_DB`        | `postgres`    | Base de datos (en compose: `albums`)             |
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
├── container-entrypoint.sh    # levanta PostgreSQL y la API en el mismo contenedor
├── postgres-init.sql          # esquema y datos de ejemplo (primer arranque)
├── Dockerfile                 # build multi-stage (builder + postgres:17-alpine)
├── docker-compose.yml         # volumen para los datos de PostgreSQL
├── Makefile
└── .env.example
```

## Consultas ORM

`internal/store/orm` ofrece una API encadenable inspirada en Supabase. Los filtros y
valores de escritura se envían como parámetros:

```go
client := orm.New(db)
err := client.From("albums").
    Select("id", "title", "price").
    Eq("artist_id", "1").
    Order("title", true).
    Limit(10).
    All(ctx, func(rows *sql.Rows) error {
        for rows.Next() {
            var id, title string
            var price float64
            if err := rows.Scan(&id, &title, &price); err != nil {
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
imagen de PostgreSQL, donde `container-entrypoint.sh` arranca la base de datos
(y ejecuta `postgres-init.sql` solo cuando el directorio de datos está vacío),
espera a que esté lista y lanza la API; ante una señal detiene ambos procesos.

Los datos se conservan en el volumen `pgdata` de `docker compose`.

## Nombre del módulo

El módulo se llama `github.com/henvisi-1994/api-golang`.
