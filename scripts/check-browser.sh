#!/bin/sh
# Run destructive browser flows on a fresh synthetic stack. Keep dev volumes intact.
set -eu
cd "$(dirname "$0")/.."
random_hex() { od -An -N24 -tx1 /dev/urandom | tr -d ' \n'; }
project="link-browser-$(random_hex)"
export POSTGRES_PASSWORD="$(random_hex)" MINIO_ROOT_PASSWORD="$(random_hex)"
export LINK_MODE=synthetic LINK_NOW=2027-01-03T08:00:00Z
export WEB_PORT="${LINK_E2E_PORT:-13000}" API_PORT=0 MINIO_CONSOLE_PORT=0
case "$WEB_PORT" in ''|*[!0-9]*|0) echo "Invalid browser port" >&2; exit 1;; esac
# Reject an occupied port before any browser can reach a different stack.
node -e 'const server = require("node:net").createServer()
server.listen(Number(process.env.WEB_PORT), "127.0.0.1", () => server.close())'
root=$PWD
stack() {
  docker compose --env-file /dev/null -p "$project" -f "$root/compose.yaml" -f "$root/compose.browser.yaml" "$@"
}
stack config --quiet
dir=$(mktemp -d /tmp/link-browser.XXXXXXXX)
cleanup() {
  if [ -n "${server:-}" ]; then kill "$server" 2>/dev/null || true; fi
  cd "$root"
  rm -rf "${dir:?}"
  # Only this invocation's random project owns these volumes.
  stack down -v
}
trap cleanup EXIT
stack up -d --no-build --wait --wait-timeout 600 worker
api=$(stack port api 8080)
case "$api" in 127.0.0.1:*) export API_ORIGIN="http://$api";; *) exit 1;; esac
# Keep Next's build output and generated types separate from any live server.
tar --exclude=.next --exclude=node_modules --exclude=test-results --exclude='.env*' \
  -cf "$dir/source.tar" apps/web packages package.json package-lock.json
tar -xf "$dir/source.tar" -C "$dir"
ln -s "$root/node_modules" "$dir/node_modules"
cd "$dir"
unset NO_COLOR FORCE_COLOR
export NEXT_TELEMETRY_DISABLED=1
npm run build
node node_modules/next/dist/bin/next start apps/web -H 127.0.0.1 -p "$WEB_PORT" &
server=$!
cd "$root"
tries=0
until curl -fsS "http://127.0.0.1:$WEB_PORT/v1/pages/ava" >/dev/null 2>&1; do
  kill -0 "$server"
  tries=$((tries+1))
  [ "$tries" -lt 60 ] || exit 1
  sleep 1
done
kill -0 "$server"
LINK_PRODUCTION_BUILD=1 LINK_E2E_PORT="$WEB_PORT" npm run e2e -w apps/web -- "$@"
