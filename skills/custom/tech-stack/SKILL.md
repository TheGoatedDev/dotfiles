---
name: tech-stack
description: Use when starting a new project, scaffolding an app, choosing a library or framework, or adding a dependency. Defines the user's default TypeScript stack (TanStack Router SPA, Hono, Postgres + Drizzle, Zod, shadcn/ui, Expo, OpenTelemetry). Also when the user says "my stack", "usual stack" or "set up a new app".
---

# Tech stack

Defaults for new work. In an existing project, follow what the project already uses, even when it differs from this list. The exception is the Required section.

Look up current docs with `find-docs` before you write setup code for any item below. Do not rely on memory for API details.

## Required

These apply in every project, new or existing. When one is missing, add it. When the project uses an alternative (for example ESLint instead of Biome), keep it and ask before you swap.

- Toolchain pins: `packageManager` (`pnpm@<version>`) in the root `package.json`, and the Node version in `.node-version`. CI reads both.
- Lint / format: Biome with the Ultracite preset (`ultracite check`, `ultracite fix`). CI also runs `typos` and `actionlint` (`pipeline-standards`).
- Git hooks: Husky, lint-staged, commitlint and the `pre-push` audit, as in the Git hooks row.
- Vulnerabilities: `pnpm audit --prod --audit-level high`, in `pre-push` and CI.
- Version pins: exact versions in the pnpm catalog (`catalogMode: strict`, `saveExact: true`), checked with `syncpack lint` (see `folder-structure`, Version pinning).
- Tests: Vitest, and Playwright for E2E (see Testing).

## Core

| Layer | Choice | Related skill |
|-------|--------|---------------|
| Language | TypeScript (strict). Go for services and CLIs, Rust for services and workers where performance justifies it, Python where its ecosystem is the reason (ML, data) and for scripts | `go-stack`, `rust-stack`, `python-stack` |
| Runtime / package manager | Node + pnpm (workspaces, catalogs) | `pnpm` |
| Monorepo | Turborepo, only when there are several packages | `turborepo` |
| Lint / format | Biome with the Ultracite preset. Set up with `pnpm dlx ultracite init --pm pnpm --linter biome --frameworks <react vitest drizzle turborepo …> --integrations husky lint-staged`. No `--agents`, `--editors` or `--hooks`: the skills cover agent rules. `biome.jsonc` extends `ultracite/biome/core` plus one preset per framework (for example `ultracite/biome/react`). Pin `ultracite` and `@biomejs/biome` in the catalog | |
| Git hooks | Husky at the repo root. `pre-commit`: lint-staged runs `ultracite fix` on staged files (plus `gofumpt`, `rustfmt`, and `ruff format` + `ruff check --fix` when the repo has Go, Rust or Python), and the version pin check when a manifest is staged. `commit-msg`: commitlint with `@commitlint/config-conventional` (Release Please reads Conventional Commits). `pre-push`: `pnpm audit --prod --audit-level high`, then `turbo run audit` (the Go, Rust and Python scanners, when the repo has them). Typecheck and tests stay in CI | `pipeline-standards` |
| Web framework | TanStack Router (file-based routes) + Vite, client-only SPA. TanStack Start only when a page needs SSR or SEO, and ask first | |
| Server state | TanStack Query (router integration) | |
| API | Hono + `@hono/zod-openapi` | `api-standards` |
| API client | Kubb (generated from OpenAPI) | `api-standards` |
| Database | Postgres | |
| ORM / migrations | Drizzle (`drizzle-kit`). It owns the migrations when TS is the main backend | `folder-structure` |
| Validation | Zod 4 | |
| Env vars | `@t3-oss/env-core` (Zod, client/server split) | |
| DI | awilix (`PROXY`, `strict`, factory functions, scope per request/job) | |
| Expected errors | neverthrow (`Result`, `ResultAsync`, `safeTry`). Unexpected failures throw | |

## App

| Concern | Choice |
|---------|--------|
| UI | shadcn/ui + Tailwind CSS (`shadcn` skill) |
| Icons / toasts | `lucide-react`, `sonner` |
| Forms | React Hook Form + `@hookform/resolvers/zod` + shadcn `Form` |
| Client state | React state + TanStack Router search params; Zustand for global state |
| Dates | `date-fns` |
| IDs | CUID2 (`@paralleldrive/cuid2`) |
| Email | Resend + React Email |
| File storage | S3-compatible API: `s3mini` default; `aws4fetch` for signing/presign only; `@aws-sdk/client-s3` only for features the light clients lack |
| Payments | Polar for selling to individuals (merchant of record); Stripe for B2B or marketplaces |
| AI / LLM | Vercel AI SDK |
| i18n | Paraglide JS (inlang), shared `packages/i18n` |
| Product analytics / flags / client errors | PostHog (`posthog:*` skills) |

## Telemetry

OpenTelemetry for traces, metrics and logs on the server. What to record, and how, is in the `o11y-standards` skill (wide events).

- Node: `@opentelemetry/sdk-node` + `@opentelemetry/auto-instrumentations-node`, loaded with `node --import ./instrumentation.ts` before the app.
- Hono routes: `@hono/otel`. Drizzle queries come through the `pg` auto-instrumentation.
- Logs: `pino`, bridged with `@opentelemetry/instrumentation-pino` so records carry trace IDs. Log only outside a unit of work (startup, shutdown); inside one, add fields to the wide event.
- Export plain OTLP only. Configure with `OTEL_*` env vars (`OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_SERVICE_NAME`). No vendor SDKs or distros. The backend is chosen per project.
- Manual spans only for business operations.
- Server only. Browser and mobile errors and replays stay in PostHog.

## Mobile

| Concern | Choice |
|---------|--------|
| Framework | Expo + Expo Router, builds and releases via EAS |
| Styling | NativeWind |
| i18n | Same Paraglide `packages/i18n`, locale from `expo-localization` |
| Layout | Same Turborepo as web: `apps/web`, `apps/mobile`, shared `packages/*` |

## Testing

- Unit / component: Vitest + `@testing-library/react` + happy-dom.
- DB: PGlite for Drizzle tests. Testcontainers Postgres when you need real Postgres extensions.
- E2E: Playwright.

## Rules

- IDs: Drizzle `text('id').primaryKey().$defaultFn(() => createId())`. Postgres cannot generate CUID2, so raw SQL inserts must pass an ID.
- One Zod schema per form, shared by the client form and the Hono route. The API always validates again.
- The SPA has no server code. Data, auth and file uploads go through the API.
- Do not add an alternative to a listed choice (for example Prisma, ESLint, Prettier, NextAuth, Express, Formik, inversify, tsyringe, Effect) unless the user asks.
- Need something not listed? Prefer the standard library or a dependency the project already has. Ask before you add a new framework-level dependency.
- Import alias: `@/*` in every app and package `tsconfig.json`, mapped to `./src/*`, or to `./*` when the package has no `src/`. Use it instead of `../` chains. Each package's `@/` points at its own root; import other workspace packages by package name, never through an alias. The bundler or runtime must resolve the alias too (Vite, Expo, Vitest, the Node build); check with `find-docs`.

## Per project (ask the user)

Auth, deployment and hosting (the pipeline around it is in `pipeline-standards`), telemetry backend, background jobs, realtime, rate limiting, storage provider.
