#!/bin/sh
# Arranque del contenedor. Si corre como root (p. ej. Railway monta el volumen como root), entrega la carpeta
# de datos al usuario sin privilegios y sigue como él: el servidor nunca corre como root.
set -e
if [ "$(id -u)" = "0" ]; then
  mkdir -p "${UPLOAD_DIR:-/data/uploads}"
  chown -R app:app /data 2>/dev/null || true
  exec su-exec app /app/server "$@"
fi
exec /app/server "$@"
