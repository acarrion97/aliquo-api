#!/bin/sh
set -eu

app_pid=""
postgres_pid=""
schema=/docker-entrypoint-initdb.d/001-plataforma-base.sql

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
    until "$@" >/dev/null 2>&1; do
        tries=$((tries + 1))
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
    wait_until_ready psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -c 'select 1'
    psql -v ON_ERROR_STOP=1 "$DATABASE_URL" -f "$schema"
else
    # Modo autónomo: PostgreSQL dentro del propio contenedor.
    /usr/local/bin/docker-entrypoint.sh postgres -c listen_addresses=127.0.0.1 &
    postgres_pid=$!
    wait_until_ready pg_isready -h 127.0.0.1 -p "${PGPORT:-5432}" -U "${POSTGRES_USER:-postgres}" -d "${POSTGRES_DB:-postgres}"

    # Aplica el esquema Plataforma Base en cada arranque. Es idempotente y
    # también actualiza volúmenes existentes, cuyo init solo corre una vez.
    psql -v ON_ERROR_STOP=1 \
        -U "${POSTGRES_USER:-postgres}" \
        -d "${POSTGRES_DB:-postgres}" \
        -f "$schema"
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
