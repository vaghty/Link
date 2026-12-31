#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
docker compose version >/dev/null
if [ ! -f .env ]; then
  umask 077
  random_hex() { od -An -N24 -tx1 /dev/urandom | tr -d ' \n'; }
  sed \
    -e "s/^POSTGRES_PASSWORD=.*/POSTGRES_PASSWORD=$(random_hex)/" \
    -e "s/^MINIO_ROOT_PASSWORD=.*/MINIO_ROOT_PASSWORD=$(random_hex)/" \
    -e "s/^GRAFANA_ADMIN_PASSWORD=.*/GRAFANA_ADMIN_PASSWORD=$(random_hex)/" \
    .env.example > .env
  echo "Created .env with local credentials (not tracked by Git)."
fi
docker compose config --quiet
# Migration and worker use the same image as the API. Export that tag once.
docker compose build api web
docker compose up --no-build -d --wait --wait-timeout 360
docker compose ps -a
echo "Open http://localhost:$(sed -n 's/^WEB_PORT=//p' .env | head -n 1)."
