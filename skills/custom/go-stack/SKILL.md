---
name: go-stack
description: Use when starting, scaffolding or adding a dependency to a Go service, worker or CLI, or when choosing a Go library. Defines the user's default Go stack (huma on net/http, sqlc + pgx on Drizzle migrations, caarlos0/env, cobra, slog + OpenTelemetry, testify + testcontainers, golangci-lint v2 + gofumpt + govulncheck). Also when the user says "Go stack", "golang service" or "set up a Go app".
---

# Go stack

Defaults for new Go code. In an existing project, follow what the project already uses, even when it differs from this list. The exception is the Required section.

Go is for services and CLIs. Where the module sits in the monorepo, and how Turborepo runs it, is in `folder-structure`. API conventions (URLs, errors, pagination) are in `api-standards` and apply unchanged. Look up current docs with `find-docs` before you write setup code. Do not rely on memory for API details.

## Required

These apply in every project, new or existing. When one is missing, add it. When the project uses an alternative (for example ESLint instead of Biome), keep it and ask before you swap.

- Toolchain pin: the `go` and `toolchain` lines in `go.mod`.
- Lint / format: `golangci-lint` v2 with the `.golangci.yml` below, `gofumpt`, `govulncheck`.
- Git hooks: the repo's Husky setup (`tech-stack`), with lint-staged running `gofumpt -w` on `.go` files.
- Tests: `go test -race ./...` with `testify/require`.

## Core

| Concern | Choice |
|---------|--------|
| Toolchain | `go` and `toolchain` lines in `go.mod`. CI reads them with `actions/setup-go` `go-version-file` |
| HTTP + OpenAPI | huma v2 (`github.com/danielgtaylor/huma/v2`) on a stdlib `http.ServeMux` (`humago` adapter). Code first: the operation structs are the spec |
| Database | `sqlc` + `pgx/v5` (`sql_package: pgx/v5`). Queries are SQL files |
| Migrations | None in Go. `packages/db` (Drizzle) owns every migration |
| Wiring | Constructors called by hand in `cmd/<bin>/main.go`. No DI container |
| Config / env | `github.com/caarlos0/env/v11` into a typed struct (`env.ParseAs[Config]()`). Fail at startup on a missing value |
| Errors | `error` values, wrapped with `fmt.Errorf("...: %w", err)`. Sentinel or typed errors for the cases a caller branches on |
| CLI | `cobra` for a CLI with subcommands. Stdlib `flag` for a single-command tool |
| Jobs | Per project. When a Go service needs jobs, use River (`riverqueue/river`) on the same Postgres |
| Auth | Better Auth `jwt` plugin. Verify the bearer JWT locally against `/api/auth/jwks` (cached) |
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

- `sqlc.yaml` points `schema:` at `packages/db/drizzle` (the folder, unchanged). sqlc reads only the top-level `.sql` files, in name order.
- Set `analyzer: { database: false }` so `sqlc generate` and `sqlc diff` work without a database. Keep the `database:` block for `sqlc vet`.
- jsonb columns with a contract: map them to the generated type with an `overrides` entry per column. Opaque jsonb stays `[]byte`.
- Commit the sqlc output (`internal/dbq`).
- River's tables come in through Drizzle: `river migrate-get --all --exclude-version 1 --up > up.sql`, pasted into a `drizzle-kit generate --custom` migration. Never run `river migrate-up`.

## Auth

- Set the Better Auth `jwt` plugin's `issuer` and `audience` explicitly. Check signature, `iss`, `aud` and `exp` on every request. With the default issuer and audience, a session JWT also passes as an access token.
- Clients get the token from `GET /api/auth/token`. Its default lifetime is 15 minutes, so revocation waits at most that long.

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

- The package `lint` script runs `golangci-lint run` and `govulncheck ./...`.
- lint-staged runs `gofumpt -w` on staged `.go` files.
- Tests: `go test -race ./...`.

## Rules

- Do not add an alternative to a listed choice (for example Gin, Echo, Fiber, GORM, ent, viper, uber `fx`, google `wire`) unless the user asks.
- Need something not listed? Prefer the standard library. Ask before you add a framework-level dependency.
