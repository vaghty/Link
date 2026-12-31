#!/bin/sh
# Use a disposable cluster so race tests never modify the running development DB.
set -eu
cd "$(dirname "$0")/.."
password=$(od -An -N24 -tx1 /dev/urandom | tr -d ' \n')
export POSTGRES_PASSWORD="$password"
id=$(docker run -d --rm --tmpfs /var/lib/postgresql/data:size=512m -p 127.0.0.1::5432 -e POSTGRES_PASSWORD postgres:17-alpine)
trap 'docker stop "$id" >/dev/null' EXIT
port=$(docker port "$id" 5432/tcp | cut -d: -f2)
export PGHOST=127.0.0.1 PGPORT="$port" PGUSER=postgres PGPASSWORD="$password"
tries=0
until docker exec "$id" pg_isready -h 127.0.0.1 -U postgres >/dev/null; do
  tries=$((tries+1))
  [ "$tries" -lt 300 ] || { echo "PostgreSQL startup timed out" >&2; exit 1; }
  sleep 1
done
export DATABASE_URL="postgres://postgres:$password@127.0.0.1:$port/postgres?sslmode=disable"
go run ./apps/api/cmd/migrate
for fixture in docs/data/seed.sql database/seed.sql; do
  docker exec -i "$id" psql -X -U postgres -v ON_ERROR_STOP=1 < "$fixture"
done
TEST_DATABASE_URL="$DATABASE_URL" go test -race -count=1 ./...
docker exec "$id" createdb -U postgres reference
docker exec -i "$id" psql -X -U postgres -d reference -v ON_ERROR_STOP=1 < docs/data/schema.sql
PGDATABASE=reference python3 docs/data/check.py
sh scripts/check-restore.sh "$id"
