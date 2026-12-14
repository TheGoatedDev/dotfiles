---
name: go-stack
description: Use when starting, scaffolding or adding a dependency to a Go service, worker or CLI, or when choosing a Go library. Defines the user's default Go stack (huma on net/http, sqlc + pgx, goose when Go is the main backend, caarlos0/env, cobra, slog + OpenTelemetry, testify + testcontainers, golangci-lint v2 + gofumpt + govulncheck). Also when the user says "Go stack", "golang service" or "set up a Go app".
---

# Go stack

Defaults for new Go code. In an existing project, follow what the project already uses, even when it differs from this list. The exception is the Required section.

Go is for services and CLIs. Where the module sits in the monorepo, and how Turborepo runs it, is in `folder-structure`. API conventions (URLs, errors, pagination) are in `api-standards` and apply unchanged. Look up current docs with `find-docs` before you write setup code. Do not rely on memory for API details.

## Required

These apply in every project, new or existing. When one is missing, add it. When the project uses an alternative (for example ESLint instead of Biome), keep it and ask before you swap.

- Toolchain pin: the `go` and `toolchain` lines in `go.mod`.
- Version pins: one version per dependency across modules, checked with `go work sync && go mod tidy -diff` (see `folder-structure`, Version pinning).
- Lint / format: `golangci-lint` v2 with the `.golangci.yml` below, `gofumpt`, `govulncheck`.
- Git hooks: the repo's Husky setup (`tech-stack`), with lint-staged running `gofumpt -w` on `.go` files, and `pre-push` running the `audit` task.
- Tests: `go test -race ./...` with `testify/require`.

## Core

| Concern | Choice |
|---------|--------|
| Toolchain | `go` and `toolchain` lines in `go.mod`. CI reads them with `actions/setup-go` `go-version-file` |
| HTTP + OpenAPI | huma v2 (`github.com/danielgtaylor/huma/v2`) on a stdlib `http.ServeMux` (`humago` adapter). Code first: the operation structs are the spec |
| Database | `sqlc` + `pgx/v5` (`sql_package: pgx/v5`). Queries are SQL files |
| Migrations | `goose` v3, only when Go is the main backend. Otherwise none: the main backend's language owns them |
| Wiring | Constructors called by hand in `cmd/<bin>/main.go`. No DI container |
| Config / env | `github.com/caarlos0/env/v11` into a typed struct (`env.ParseAs[Config]()`). Fail at startup on a missing value |
| Errors | `error` values, wrapped with `fmt.Errorf("...: %w", err)`. Sentinel or typed errors for the cases a caller branches on |
| CLI | `cobra` for a CLI with subcommands. Stdlib `flag` for a single-command tool |
| Jobs | Per project. When a Go service needs jobs, use River (`riverqueue/river`) on the same Postgres |
| Tests | Stdlib `testing` + `github.com/stretchr/testify/require`. Postgres via `testcontainers-go/modules/postgres` |
| Lint / format | `golangci-lint` v2 with `gofumpt` as formatter. `govulncheck` |

## HTTP and the contract

- Register every operation with `huma.Register` and an `OperationID` in the `api-standards` form (`listOrders`, `getOrder`).
- Put validation in struct tags: `format:"email"`, `maxLength:"500"`, `minimum:"1"`, `enum:"pending,paid"`. They reach the spec, and from it the Kubb Zod schemas.
- huma's default error body is RFC 9457 problem+json. Override `huma.NewError` to add the `code` field and the `errors[]` extension from `api-standards`.
- `cmd/openapi/main.go` builds the API on a bare mux and prints `api.OpenAPI()` as JSON. It never starts the server. The Turbo `generate` task runs it, then Kubb (see `api-standards` `references/client.md`).
- When the Go API is the main API, it owns the contract: job and event payloads are Go structs, registered as spec components with `api.OpenAPI().Components.Schemas.Schema(reflect.TypeOf(T{}), true, "")`.
- When the main API is TypeScript, payload types come from `packages/contracts/gen/go` instead. Do not write a second struct by hand.

## Database

The main backend's language owns the migrations, and every other language reads `packages/db/schema.sql` (see `folder-structure`).

- Go is main: `packages/db` is a Go module in `go.work`, holding `migrations/*.sql` (goose `-- +goose Up` / `-- +goose Down`) and an `embed.go` that exports them as an `embed.FS`. `//go:embed` cannot reach `..`, so the app imports the module instead. Run them at startup or in the deploy with `goose.NewProvider(goose.DialectPostgres, db, migrations.FS)`. Name files with a timestamp prefix: sqlc reads them in name order.
- Go is not main: never run migrations.
- `sqlc.yaml` points `schema:` at `packages/db/schema.sql`, whoever owns the migrations. Use sqlc 1.31 or newer: older versions fail on the `\restrict` lines that current `pg_dump` writes.
- Set `analyzer: { database: false }` so `sqlc generate` and `sqlc diff` work without a database. Keep the `database:` block for `sqlc vet`.
- jsonb columns with a contract: map them to the generated type with an `overrides` entry per column. Opaque jsonb stays `[]byte`.
- Commit the sqlc output (`internal/dbq`).
- River's tables come in through the owner's migrations: `river migrate-get --all --exclude-version 1 --up` gives the SQL (a `drizzle-kit generate --custom` migration, a goose file, an Alembic `op.execute`). Never run `river migrate-up`.

## Telemetry

Same model as `o11y-standards`: one root span per unit of work, fields added to it, no log lines inside a unit of work.

- HTTP: `otelhttp` around the mux. Postgres: `github.com/exaring/otelpgx` as the pgx tracer.
- Logs: `log/slog`, bridged with `go.opentelemetry.io/contrib/bridges/otelslog`. Only outside a unit of work.
- Export OTLP, configured with `OTEL_*` env vars. Use `go.opentelemetry.io/contrib/exporters/autoexport` so `OTEL_EXPORTER_OTLP_PROTOCOL` works too.
- The event helper lives in `internal/platform/telemetry` and writes to the root span from the request context.

## Checks

`.golangci.yml`:

```yaml
version: "2"
linters:
  default: standard
  enable: [gosec, errorlint, exhaustive]
formatters:
  enable: [gofumpt]
```

- The package `lint` script runs `golangci-lint run`. The `audit` script runs `govulncheck ./...`.
- lint-staged runs `gofumpt -w` on staged `.go` files.
- Tests: `go test -race ./...`.

## Rules

- Do not add an alternative to a listed choice (for example Gin, Echo, Fiber, GORM, ent, viper, uber `fx`, google `wire`) unless the user asks.
- Need something not listed? Prefer the standard library. Ask before you add a framework-level dependency.
