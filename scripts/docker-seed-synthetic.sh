#!/bin/sh
set -eu
[ "${LINK_MODE:-}" = synthetic ] || { echo "Seed requires LINK_MODE=synthetic" >&2; exit 1; }
# Use same seed files as docker-seed.sh but enforce synthetic mode
DATABASE_URL="${DATABASE_URL:?required}"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
for name in reference runtime; do
  sed '/^[[:space:]]*BEGIN;[[:space:]]*$/d; /^[[:space:]]*COMMIT;[[:space:]]*$/d' "/seed/$name.sql" > "$tmp/$name.sql"
done
psql "$DATABASE_URL" -X -v ON_ERROR_STOP=1 --single-transaction -f "$tmp/reference.sql" -f "$tmp/runtime.sql"
echo "Synthetic fixtures initialized for browser tests"
