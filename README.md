# tercuman

AI-first, open-source translation management platform.

Architecture is documented as [Architecture Decision Records](docs/adr/README.md).

## Development

Requirements: Go 1.26+, Docker.

```sh
# Postgres with the non-superuser application role (TERCUMAN_POSTGRES_PORT defaults to 5432)
docker compose -f deploy/docker-compose.yml up -d --wait

export TERCUMAN_DATABASE_URL='postgres://tercuman:tercuman@localhost:5432/tercuman?sslmode=disable'
export TERCUMAN_LOG_FORMAT=text

go run ./cmd/api      # HTTP API on :8080 (migrates the database on start)
go run ./cmd/worker   # job queue worker; health on :9090/healthz
```

Tests (database tests are skipped unless `TERCUMAN_TEST_DATABASE_URL` is set):

```sh
TERCUMAN_TEST_DATABASE_URL='postgres://tercuman:tercuman@localhost:5432/tercuman_test?sslmode=disable' \
  go test -race ./...
```

### Configuration

| Variable | Default | |
|---|---|---|
| `TERCUMAN_DATABASE_URL` | — | required |
| `TERCUMAN_DATABASE_AUTO_MIGRATE` | `true` | run migrations on start |
| `TERCUMAN_API_ADDRESS` | `:8080` | |
| `TERCUMAN_WORKER_HEALTH_ADDRESS` | `:9090` | |
| `TERCUMAN_WORKER_CONCURRENCY` | `10` | jobs worked in parallel |
| `TERCUMAN_SHUTDOWN_TIMEOUT` | `30s` | graceful shutdown budget |
| `TERCUMAN_LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |
| `TERCUMAN_LOG_FORMAT` | `json` | `json` or `text` |

The API has no authentication yet; don't expose it publicly.
