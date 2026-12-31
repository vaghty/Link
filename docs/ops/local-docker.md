# Local Docker development (synthetic only)

This stack runs the actual Go API, migration command, worker, and Next.js web
application. PostgreSQL, Redis and MinIO run in containers. The optional
observability override uses the repository's existing configurations.
It is not a production deployment. All published ports are loopback-only;
do not expose synthetic authentication, payment or delivery to a network.

## Start (Windows Docker Desktop + WSL2, Linux or macOS)

Install Docker Engine/Desktop with Compose v2, Git and working image-registry
access. On Windows enable WSL integration for your Ubuntu distribution.
Clone or update the dev branch, then from the repository root:

```sh
sh scripts/docker-up.sh
docker compose ps -a
docker compose logs -f api worker web
```

The script creates an ignored .env with randomly generated local passwords if
one does not already exist; it never overwrites your configuration.
Alternatively copy .env.example to .env and replace the local passwords
before running docker compose up --build -d. The PostgreSQL password must be
URL-safe. Do not change database credentials after initialization without
also updating the persisted database. Existing .env settings are not uploaded.

Migration, seed and minio-init are one-shot services. Exit 0 is normal.
The seed runs both fixtures atomically on a fresh DB, then skips on later starts.
The fixed LINK_NOW matches the sample dates; set LINK_NOW= to use real time.
With a real clock, sample subscriptions and appointments may be expired.

## Object storage image availability

Original MinIO images on Quay and Docker Hub are no longer anonymously
pullable. The default local-only stack uses versioned images published by
ClickHouse on Docker Hub (https://hub.docker.com/r/clickhouse/minio-minio
and https://hub.docker.com/r/clickhouse/minio-mc). These are third-party
images, not upstream MinIO support or a production security recommendation.
Override MINIO_IMAGE and MINIO_MC_IMAGE in .env if necessary. Existing .env
files work without changes because Compose supplies defaults.

If registry access still blocks MinIO, a fresh disposable local database
can use the application's existing PostgreSQL media-storage fallback:

```sh
docker compose -f compose.yaml -f compose.postgres-media.yaml up -d --build
```

This override requires Compose v2.24.4+ and omits MinIO and its bucket
initializer. Do not switch an existing environment that already stores
media in MinIO to this mode without migrating its objects. Use the same
two -f flags for subsequent commands.

## Open

- http://localhost:3000 — main web; http://localhost:3000/?studio=ava — sample business
- http://localhost:3000/owner?bid=1 — owner; http://localhost:3000/admin — admin
- http://localhost:8080/ready — API readiness (204)
- http://localhost:9001 — MinIO console, credentials from .env

Use localhost, not a different hostname, for browser sessions: APP_ORIGIN is
set to localhost and the configured WEB_PORT. PostgreSQL and Redis are not
published. For local database inspection use docker compose exec postgres psql.
Media buckets are created privately; image uploads are proxied by the API.

Test accounts and OTP are defined by the synthetic fixtures and application;
use only the repository's test data. No real SMS, FCM or payments are sent.
The web image runs Next.js in development mode; after code changes rebuild it
with docker compose up -d --build web. No host Node or Go installation needed.

## Optional observability

```sh
docker compose -f compose.yaml -f compose.observability.yaml up -d --build
```

Grafana: http://localhost:3001, login admin with GRAFANA_ADMIN_PASSWORD from
.env. Prometheus, Loki, Tempo and Alloy stay on the Compose network.
The optional raw log volume is local and can grow; it is not a production
retention system. Loki and Tempo use ephemeral container storage.
Use the same two -f flags for logs, stop and down when the override is enabled.

## Operations

```sh
docker compose ps -a
docker compose logs --tail=100 migrate seed minio-init api worker web
docker compose stop
docker compose up -d --build
docker compose down
```

The default down retains PostgreSQL and MinIO volumes. Do not use down -v
unless you explicitly intend to erase your disposable local data.
Use the same project name and .env on subsequent runs. If an image pull
fails, check registry connectivity and the image tag. Do not bypass the
synthetic-mode runtime guard to deploy this stack.

## Local production build with the Docker backend

If exporting the development web image stalls, use Node 24 on the host with
the same synthetic API and volumes. With an existing local .env, stop the
development web service if it is running, then run the following commands.

```sh
npm ci
sh scripts/local-web.sh
```

The script reads the published API port before building Next.js. Rebuild
after changing that port or running a build against a temporary backend.
Use Ctrl+C to stop the host web server before switching back to Compose.
See the [database recovery drill](../execution/recovery.md) for isolated testing.
