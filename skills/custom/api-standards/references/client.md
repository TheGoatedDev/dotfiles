# API client (Kubb)

Your own web and mobile apps call the API through a client that Kubb generates from the OpenAPI spec. Do not use Hono `hc`. The spec is the single contract for every consumer.

Check current Kubb docs (kubb.dev) before you write `kubb.config.ts`. Plugin options change between majors. These names are for Kubb v5.

## Plugins

- `@kubb/adapter-oas`: reads the spec. `defineConfig` (from `kubb/config`) applies it by default.
- `@kubb/plugin-ts`: types.
- `@kubb/plugin-fetch`: the HTTP client. Native `fetch`, so it works in the browser, Node and React Native.
- `@kubb/plugin-react-query`: TanStack Query hooks (`useListOrders`, `useCreateOrder`).
- `@kubb/plugin-zod`: only in these cases:
  - The main API is Go, Rust or Python. Forms use the generated Zod schemas, which carry the struct-tag or Pydantic `Field` rules (`format`, `maxLength`, `minimum`, `enum`).
  - A third-party API whose spec you do not control, with the client `validator` option.

When the main API is TypeScript, do not add `plugin-zod`. Forms use the source Zod schemas from `packages/contracts` (the `tech-stack` rule: one schema shared by client and server). The server validates its own responses, and `oasdiff` blocks breaking changes, so the client does not validate them again.

Keep the schemas in `packages/contracts` as plain wire shapes. Put `.transform()`, `z.coerce`, `.default()` and refinements at the edge (the route handler or the form), not in the shared schema. JSON Schema cannot express them, so they drop out of the spec or change it. Then `z.input` and `z.output` differ, and the Kubb type matches only one of them.

## Request headers

Configure the fetch client to send `X-PostHog-Session-ID` and `X-PostHog-Distinct-ID` (from the PostHog SDK), `X-Client-Version` and `X-Client-Platform` on every call. On a failed call, attach the response's `X-Request-Id` to the PostHog exception as `request_id`. The `o11y-standards` skill uses these to link sessions to traces.

## Layout and lifecycle

- Generated code lives in `packages/api-client`, in `src/<service>/` for each API spec. `defineConfig` takes an array with one entry per spec. `operationId` must be unique within a spec, not across specs.
- A build script exports each spec to a file (for example `packages/api-client/specs/api.json`). Do not fetch it from a running server:
  - Hono: import the app and call its spec generator.
  - Go: run `cmd/openapi` (see `go-stack`).
  - Rust: run the crate's `generate` binary (see `rust-stack`).
  - Python: run `python -m <pkg>.openapi` (see `python-stack`).
- A Turbo `generate` task runs the export, then `kubb generate`.
- Commit the generated output, so PR diffs show contract changes.

## CI

1. Run `generate`, then fail if `git diff --exit-code packages/api-client` shows a change. The committed client must match the code.
2. Run `oasdiff breaking <spec on main> <spec on branch> --fail-on ERR` for each spec. Fail on breaking changes inside `/v1`.
