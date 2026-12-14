---
name: rust-stack
description: Use when starting, scaffolding or adding a dependency to a Rust service, worker or CLI, or when choosing a Rust crate. Defines the user's default Rust stack (axum + tokio + tower, utoipa, sqlx, sqlx migrate when Rust is the main backend, thiserror + anyhow, clap, tracing + OpenTelemetry, clippy + cargo-deny + cargo-machete + nextest). Also when the user says "Rust stack", "Rust service" or "set up a Rust app".
---

# Rust stack

Defaults for new Rust code. In an existing project, follow what the project already uses, even when it differs from this list. The exception is the Required section.

Rust is for services and workers where performance justifies it, and for CLIs. Go (`go-stack`) or Hono (`tech-stack`) is the default for an ordinary service. Where the crate sits in the monorepo, and how Turborepo runs it, is in `folder-structure`. API conventions in `api-standards` apply unchanged. Look up current docs with `find-docs` before you write setup code. Do not rely on memory for API details.

## Required

These apply in every project, new or existing. When one is missing, add it. When the project uses an alternative (for example ESLint instead of Biome), keep it and ask before you swap.

- Toolchain pin: `rust-toolchain.toml` at the repo root.
- Version pins: every dependency in `[workspace.dependencies]` with an exact `=1.2.3`, crates use `dep.workspace = true`. Checked by `cargo deny check bans` and `scripts/check-pins.py` (see `folder-structure`, Version pinning).
- Lint / format: `clippy -D warnings`, `rustfmt`, `cargo-deny`, `cargo-machete`.
- Git hooks: the repo's Husky setup (`tech-stack`), with lint-staged running `rustfmt` on `.rs` files, and `pre-push` running the `audit` task.
- Tests: `cargo nextest`.

## Core

| Concern | Choice |
|---------|--------|
| Toolchain | `rust-toolchain.toml` at the repo root. Edition 2024. One Cargo workspace at the root |
| Runtime | `tokio` |
| HTTP | `axum`. Middleware as `tower` / `tower-http` layers (`TraceLayer`, timeout, CORS) |
| OpenAPI | `utoipa` + `utoipa-axum`, when the service serves HTTP to the apps |
| Database | `sqlx` (`postgres`, `runtime-tokio`, `macros`, `json`, `chrono`). Compile-time checked `query!` / `query_as!` |
| Migrations | `sqlx migrate`, only when Rust is the main backend. Otherwise none: the main backend's language owns them |
| Errors | `thiserror` in library crates, `anyhow` in binaries. A service maps its errors to problem+json |
| CLI and env | `clap` (derive). Env through `#[arg(env = "...")]`, so services and CLIs read config the same way |
| Serialization | `serde`, `serde_json` |
| Tests | `cargo nextest`. Postgres tests run against a database built from `packages/db/schema.sql`, or from the migrations when Rust is main |
| Lint / format | `clippy -D warnings`, `rustfmt`, `cargo-deny`, `cargo-machete`. `clippy::pedantic` is opt-in per crate |

## The contract

- When a Rust service serves the apps, its spec comes from `utoipa` derives. A `generate` binary prints `ApiDoc::openapi().to_pretty_json()` without starting the server, and the Turbo `generate` task hands it to Kubb.
- When the Rust service is the main API, it owns the contract: job and event payloads are Rust types registered in the `ApiDoc` components.
- When the main API is TypeScript or Go, payload types come from `packages/contracts/gen/rust` (generated with `cargo typify`). Do not write a second type by hand.
- typify reads JSON Schema draft-07, not an OpenAPI document. Export from Zod with `z.toJSONSchema(schema, { target: "draft-07" })`. From an OpenAPI spec, copy `components.schemas` into a root schema's `definitions` first.

## Database

The main backend's language owns the migrations, and every other language reads `packages/db/schema.sql` (see `folder-structure`).

- Rust is main: the migrations live in `packages/db/migrations/` (`sqlx migrate add -r <name>`). Embed them with `sqlx::migrate!("../../packages/db/migrations")` (relative to the crate) and point tests at the same path: `#[sqlx::test(migrations = "../../packages/db/migrations")]`.
- Rust is not main: never use `sqlx migrate`, `sqlx::migrate!()` or `#[sqlx::test]` migrations. Load `schema.sql` into the database with `psql -f` instead. Use `#[sqlx::test(migrations = false)]`.
- Postgres enums need a Rust type and an annotation in every query:

  ```rust
  #[derive(sqlx::Type)]
  #[sqlx(type_name = "order_status", rename_all = "lowercase")]
  enum OrderStatus { Pending, Paid }

  sqlx::query_as!(Order, r#"select id, status as "status: OrderStatus" from orders"#)
  ```

- jsonb with a contract: `meta as "meta: Json<OrderMeta>"`. Opaque jsonb stays `serde_json::Value`.
- Run `cargo sqlx prepare` and commit `.sqlx/`, so builds work with `SQLX_OFFLINE=true` and no database. Re-run it after every migration, including an added enum value.
- Pin `sqlx-cli` to the same minor version as the `sqlx` crate.

## Telemetry

Same model as `o11y-standards`: one root span per unit of work, fields added to it, no log events inside a unit of work.

- `tracing` with `tracing-opentelemetry`, exporting through `opentelemetry-otlp`. Configure with `OTEL_*` env vars.
- `tower-http` `TraceLayer` creates the request span. Add fields to the root span with `Span::record`, declared up front as `tracing::field::Empty`.
- The `opentelemetry*` crates are pre-1.0. Keep them, and `tracing-opentelemetry`, on matching versions.

## Checks

- The package `lint` script runs `cargo clippy --locked -p <crate> -- -D warnings`, `cargo deny check licenses bans sources` and `cargo machete`. The `audit` script runs `cargo deny check advisories` (RustSec).
- Tests: `cargo nextest run --locked -p <crate>`.
- lint-staged runs `rustfmt --edition 2024` on staged `.rs` files.

## Rules

- Do not add an alternative to a listed choice (for example actix-web, diesel, sea-orm, async-std, eyre) unless the user asks.
- Need something not listed? Prefer the standard library or a crate the workspace already has. Ask before you add a framework-level dependency.
