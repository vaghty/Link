#!/bin/sh
# Run only against the disposable seeded cluster created by check-postgres.sh.
set -eu
id=${1:?temporary container id required}
start=$(date +%s)
docker exec "$id" pg_dump -U postgres -Fc -f /tmp/link.dump postgres
docker exec "$id" createdb -U postgres restored
docker exec "$id" pg_restore -U postgres -d restored --exit-on-error --single-transaction /tmp/link.dump
tmp=$(mktemp -d)
trap 'rm -f "$tmp/postgres" "$tmp/restored"; rmdir "$tmp"' EXIT
# Compare every row independent of heap order. Only table names and counts reach logs.
for db in postgres restored; do
  docker exec -i "$id" psql -XAtq -U postgres -v ON_ERROR_STOP=1 -d "$db" > "$tmp/$db" <<'SQL'
SELECT format('SELECT %L, count(*), md5(string_agg(row_to_json(t)::text, chr(10) ORDER BY row_to_json(t)::text)) FROM %I.%I t', tablename, schemaname, tablename)
FROM pg_tables WHERE schemaname IN ('link', 'public') ORDER BY schemaname, tablename
\gexec
SELECT schemaname, sequencename, last_value FROM pg_sequences WHERE schemaname IN ('link','public') ORDER BY 1,2;
SQL
done
test -s "$tmp/postgres"
cmp "$tmp/postgres" "$tmp/restored"
echo "Restore matched all rows and sequence values in $(($(date +%s)-start)) seconds"
cut -d '|' -f1,2 "$tmp/restored"
