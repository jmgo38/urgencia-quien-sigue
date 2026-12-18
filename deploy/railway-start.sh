#!/bin/sh
# Selección de proceso en Railway por nombre de servicio (sin start command custom).
set -eu
name="${RAILWAY_SERVICE_NAME:-api}"
role="${SERVICE_ROLE:-}"

case "$name" in
  *camas*)
    exec /usr/local/bin/camas-sim -rapido
    ;;
esac

case "$role" in
  camas|camas-sim)
    exec /usr/local/bin/camas-sim -rapido
    ;;
esac

exec /usr/local/bin/api
