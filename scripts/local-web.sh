#!/bin/sh
# Start the same synthetic backend when exporting the web image is slow.
set -eu
cd "$(dirname "$0")/.."
docker compose config --quiet
docker compose build api
docker compose up -d --no-build --wait --wait-timeout 600 worker
api=$(docker compose port api 8080)
case "$api" in
  127.0.0.1:*) export API_ORIGIN="http://$api" ;;
  *) echo "Expected a loopback API port" >&2; exit 1 ;;
esac
# Next embeds the rewrite target in routes-manifest.json during the build.
PORT=$(docker compose config --format json | node -pe 'JSON.parse(require("fs").readFileSync(0, "utf8")).services.web.ports[0].published')
export PORT
export APP_ORIGIN="http://localhost:$PORT" NEXT_TELEMETRY_DISABLED=1
npm run build
exec npm start
