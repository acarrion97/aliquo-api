#!/bin/sh
set -eu

app_pid=""
postgres_pid=""

shutdown() {
    if [ -n "$app_pid" ]; then
        kill -TERM "$app_pid" 2>/dev/null || true
    fi
    if [ -n "$postgres_pid" ]; then
        kill -TERM "$postgres_pid" 2>/dev/null || true
    fi
}
trap shutdown INT TERM

/usr/local/bin/docker-entrypoint.sh postgres -c listen_addresses=127.0.0.1 &
postgres_pid=$!

until pg_isready -h 127.0.0.1 -p "${PGPORT:-5432}" -U "${POSTGRES_USER:-postgres}" -d "${POSTGRES_DB:-postgres}" >/dev/null 2>&1; do
    if ! kill -0 "$postgres_pid" 2>/dev/null; then
        wait "$postgres_pid"
        exit 1
    fi
    sleep 1
done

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
