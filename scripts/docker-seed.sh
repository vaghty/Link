#!/bin/sh
set -eu
[ "${LINK_MODE:-}" = synthetic ] || { echo "Refusing to seed outside synthetic mode" >&2; exit 1; }
: "${DATABASE_URL:?DATABASE_URL is required}"
# Seed only once. Never modify a nonempty database that lacks our synthetic owner.
state=$(psql "$DATABASE_URL" -X -v ON_ERROR_STOP=1 -Atc "SELECT CASE WHEN NOT EXISTS (SELECT 1 FROM link.deployment_guard WHERE environment='synthetic') THEN 'protected' WHEN EXISTS (SELECT 1 FROM link.accounts WHERE mobile='test:owner') THEN 'seeded' WHEN EXISTS (SELECT 1 FROM link.accounts) THEN 'nonempty' ELSE 'empty' END")
case "$state" in
  seeded) echo "Synthetic fixture already present; skipping."; exit 0 ;;
  empty) ;;
  *) echo "Refusing to seed a nonempty database." >&2; exit 1 ;;
esac
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# Both source files have outer BEGIN/COMMIT. Remove those wrappers to make
# both fixtures one atomic transaction; a failed seed can be retried safely.
for name in reference runtime; do
  sed '/^[[:space:]]*BEGIN;[[:space:]]*$/d; /^[[:space:]]*COMMIT;[[:space:]]*$/d' "/seed/$name.sql" > "$tmp/$name.sql"
done
psql "$DATABASE_URL" -X -v ON_ERROR_STOP=1 --single-transaction -f "$tmp/reference.sql" -f "$tmp/runtime.sql"
echo "Synthetic fixtures initialized."
