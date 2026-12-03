---
name: tech-stack
description: Use when starting a new project, scaffolding an app, choosing a library or framework, or adding a dependency. Defines the user's default TypeScript stack (TanStack Router SPA, Effect 4 with HttpApi and Schema, Postgres + Drizzle, Better Auth, shadcn/ui, Expo, OpenTelemetry). Also when the user says "my stack", "usual stack" or "set up a new app".
---

# Tech stack

Defaults for new work. In an existing project, follow what the project already uses, even when it differs from this list.

Look up current docs with `find-docs` before you write setup code for any item below. Do not rely on memory for API details. For Effect, read the docs that ship in the installed package (`node_modules/effect/AGENTS.md`, `ai-docs/`) and load the `effect-ts` skill.

## Core

| Layer | Choice | Related skill |
|-------|--------|---------------|
| Language | TypeScript (strict) | |
| Runtime / package manager | Node + pnpm (workspaces, catalogs) | `pnpm` |
| Monorepo | Turborepo. Always when there is an SPA and an API, because they share `packages/contracts` | `turborepo` |
| Lint / format | Biome | |
| Effect | `effect` 4.x. Every `@effect/*` package on the same version. Pin exact versions (no `^`); see Rules | `effect-ts`, `architecture-standards` |
| Backend structure | Modules, ports as Effect services, dependency-cruiser | `architecture-standards` |
| Web framework | TanStack Router (file-based routes) + Vite, client-only SPA. TanStack Start only when a page needs SSR or SEO, and ask first | |
| Server state | TanStack Query (router integration) | |
| API | Effect HttpApi (`effect/http-api`) served by `@effect/platform-node` | `api-standards` |
| Contracts | `packages/contracts`: every schema that crosses a process or module boundary | `architecture-standards` |
| API client | `HttpApiClient` from `packages/contracts`, called in TanStack Query `queryFn`s. Kubb only for third-party consumers | `api-standards` |
| Database | Postgres | |
| ORM / migrations | Drizzle 1.0 Effect driver (`drizzle-orm/effect-postgres` on `@effect/sql-pg`), `drizzle-kit` for migrations. RC at time of writing: pin exact | |
| Auth | Better Auth, mounted with `HttpEffect.fromWebHandler`. Its Drizzle adapter needs a Promise-based Drizzle instance (`drizzle-orm/node-postgres`) on the same database; check `find-docs` | |
| Validation | Effect Schema (`effect/Schema`) | |
| Env vars | Effect `Config` on the server, provided by a Layer. The SPA decodes `import.meta.env` with Effect Schema | |

## App

| Concern | Choice |
|---------|--------|
| UI | shadcn/ui + Tailwind CSS (`shadcn` skill) |
| Icons / toasts | `lucide-react`, `sonner` |
| Forms | React Hook Form + `effectTsResolver` (`@hookform/resolvers/effect-ts`) + shadcn `Form` |
| Client state | React state + TanStack Router search params; Zustand for global state |
| Dates | `date-fns` in the UI; Effect `DateTime` in Effect code |
| IDs | CUID2 (`@paralleldrive/cuid2`) |
| Background jobs | pg-boss. Each handler runs a use case through a `ManagedRuntime` |
| Email | Resend + React Email |
| File storage | S3-compatible API: `s3mini` default; `aws4fetch` for signing/presign only; `@aws-sdk/client-s3` only for features the light clients lack |
| Payments | Polar for selling to individuals (merchant of record); Stripe (Better Auth plugin) for B2B or marketplaces |
| AI / LLM | Vercel AI SDK |
| i18n | Paraglide JS (inlang), shared `packages/i18n` |
| Product analytics / flags / client errors | PostHog (`posthog:*` skills) |
| Issues | Project's tracker, GitHub Issues by default (`development-workflow` skill) |

## Telemetry

OpenTelemetry for traces, metrics and logs on the server. What to record, and how, is in the `o11y-standards` skill (wide events).

- Node: `@opentelemetry/sdk-node` + `@opentelemetry/auto-instrumentations-node`, loaded with `node --import ./instrumentation.ts` before the app. The SDK owns the exporter.
- Effect: `OtelTracer.layerGlobal` from `@effect/opentelemetry`, so Effect spans go through the global SDK provider. Do not also add Effect's `OtlpTracer`: traces would export twice.
- Spans: `HttpMiddleware.tracer` gives one server span per request. `Effect.fn("name")` gives one span per use case. `@effect/sql-pg` uses its own wire driver, so DB spans come from Effect SQL, not from the `pg` instrumentation.
- Logs: Effect `Logger`, JSON in production. Log only outside a unit of work (startup, shutdown); inside one, add fields to the wide event.
- Export plain OTLP only. Configure with `OTEL_*` env vars (`OTEL_EXPORTER_OTLP_ENDPOINT`, `OTEL_SERVICE_NAME`). No vendor SDKs or distros. The backend is chosen per project.
- Server only. Browser and mobile errors and replays stay in PostHog.

## Mobile

| Concern | Choice |
|---------|--------|
| Framework | Expo + Expo Router, builds and releases via EAS |
| Styling | NativeWind |
| Auth | `@better-auth/expo` against the web backend |
| API client | Same `HttpApiClient` from `packages/contracts` |
| i18n | Same Paraglide `packages/i18n`, locale from `expo-localization` |
| Layout | Same Turborepo as web: `apps/web`, `apps/mobile`, `apps/api`, shared `packages/*` |

## Testing

- Effect code: `@effect/vitest` (`it.effect`, test Layers). HTTP handlers: `HttpApiTest`, no server.
- UI / component: Vitest + `@testing-library/react` + happy-dom.
- DB: real Postgres. PGlite where the Effect driver supports it; otherwise Testcontainers. Check with `find-docs`.
- E2E: Playwright.

## Rules

- Effect versions: pin `effect` and every `@effect/*` package to one exact version. The HTTP, SQL, workflow and OpenTelemetry modules are `@stability unstable` and can break in a minor release. Upgrade on purpose: read the changelog, upgrade all of them together, run the full test suite.
- In the SPA, import Effect modules by deep path (`effect/Effect`, `effect/Schema`), not from the `effect` barrel. The barrel tree-shakes poorly.
- IDs: Drizzle `text('id').primaryKey().$defaultFn(() => createId())`. Set Better Auth `advanced.database.generateId: () => createId()` so auth tables match. Postgres cannot generate CUID2, so raw SQL inserts must pass an ID.
- One Effect Schema per form, from `packages/contracts`, shared by the client form and the endpoint. The API always validates again.
- The SPA has no server code. Data, auth (Better Auth handler) and file uploads go through the API.
- Do not add an alternative to a listed choice unless the user asks. Examples: Hono, Express, Zod, Prisma, ESLint, Prettier, NextAuth, Formik, awilix or another DI container, neverthrow, `@effect/sql-drizzle` (Effect 3 only), Effect 3.
- Need something not listed? Prefer the standard library, Effect, or a dependency the project already has. Ask before you add a new framework-level dependency.

## Per project (ask the user)

Deployment and hosting (the pipeline around it is in `pipeline-standards`), telemetry backend, realtime, rate limiting, storage provider. Languages other than TypeScript have no default here.
