#!/bin/sh
set -eu

app_pid=""
postgres_pid=""
schema_dir=/docker-entrypoint-initdb.d

# apply_schemas aplica todos los SQL de init en orden alfabetico (001, 002, ...).
# Son idempotentes (CREATE ... IF NOT EXISTS), asi que tambien actualiza
# volumenes existentes, cuyo init solo corre una vez.
apply_schemas() {
    for schema in "$schema_dir"/*.sql; do
        [ -f "$schema" ] || continue
        echo "Aplicando $(basename "$schema")"
        psql -v ON_ERROR_STOP=1 "$@" -f "$schema"
    done
}

shutdown() {
    if [ -n "$app_pid" ]; then
        kill -TERM "$app_pid" 2>/dev/null || true
    fi
    if [ -n "$postgres_pid" ]; then
        kill -TERM "$postgres_pid" 2>/dev/null || true
    fi
}
trap shutdown INT TERM

# wait_for_db reintenta hasta que la base de datos acepte conexiones.
# Con una base externa se comprueba con psql; con la embebida con pg_isready.
wait_until_ready() {
    tries=0
    until err=$("$@" 2>&1 >/dev/null); do
        tries=$((tries + 1))
        echo "intento $tries: la base de datos no responde: $err" >&2
        if [ "$tries" -ge 60 ]; then
            echo "timeout esperando la base de datos" >&2
            exit 1
        fi
        if [ -n "$postgres_pid" ] && ! kill -0 "$postgres_pid" 2>/dev/null; then
            wait "$postgres_pid"
            exit 1
        fi
        sleep 1
    done
}

if [ -n "${DATABASE_URL:-}" ]; then
    # Base de datos externa: Supabase local en desarrollo, PostgreSQL
    # gestionado en producción. El Postgres embebido no se arranca.
    echo "Usando base de datos externa (DATABASE_URL)"
    # Sin esto, un host inalcanzable puede dejar psql colgado sin avisar.
    export PGCONNECT_TIMEOUT="${PGCONNECT_TIMEOUT:-10}"
    wait_until_ready psql "$DATABASE_URL" -w -v ON_ERROR_STOP=1 -c 'select 1'
    echo "Conexion con la base de datos OK"

    # Supabase Auth (GoTrue) entra como supabase_auth_admin. La imagen de
    # PostgreSQL de Supabase deja ese rol SIN contraseña (rolpassword NULL),
    # y con pg_hba en scram-sha-256 el login remoto falla siempre con
    # "password authentication failed". Solo si el rol no tiene contraseña
    # se fija la de AUTH_DB_PASSWORD (o POSTGRES_PASSWORD). Si la consulta
    # o el ALTER fallan (p. ej. usuario no superusuario) se avisa y se
    # continúa: esto no debe frenar el arranque de la API.
    auth_pass=$(printf '%s' "${AUTH_DB_PASSWORD:-${POSTGRES_PASSWORD:-postgres}}" | sed "s/'/''/g")
    if psql -tAc "select 1 from pg_authid where rolname = 'supabase_auth_admin' and rolpassword is null" "$DATABASE_URL" 2>/dev/null | grep -q '^1$'; then
        if ! psql -v ON_ERROR_STOP=1 "$DATABASE_URL" -c "ALTER ROLE supabase_auth_admin WITH PASSWORD '${auth_pass}'"; then
            echo "aviso: no se pudo fijar la contraseña de supabase_auth_admin" >&2
        fi
    fi

    apply_schemas "$DATABASE_URL"
else
    # Modo autónomo: PostgreSQL dentro del propio contenedor.
    /usr/local/bin/docker-entrypoint.sh postgres -c listen_addresses=127.0.0.1 &
    postgres_pid=$!
    wait_until_ready pg_isready -h 127.0.0.1 -p "${PGPORT:-5432}" -U "${POSTGRES_USER:-postgres}" -d "${POSTGRES_DB:-postgres}"

    apply_schemas -U "${POSTGRES_USER:-postgres}" -d "${POSTGRES_DB:-postgres}"
fi

/app/api &
app_pid=$!

if wait "$app_pid"; then
    status=0
else
    status=$?
fi

shutdown
wait "$postgres_pid" 2>/dev/null || true
exit "$status"