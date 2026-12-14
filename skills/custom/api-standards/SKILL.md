---
name: api-standards
description: Use when designing, adding, changing or reviewing an HTTP endpoint, WebSocket, SSE stream, outbound webhook or OpenAPI spec, or when setting up the Kubb API client. Defines the user's API conventions (Hono + @hono/zod-openapi, REST semantics, RFC 9457 errors, cursor pagination, /v1 versioning, Kubb codegen). Also when the user says "API design", "endpoint" or "REST conventions".
---

# API standards

Defaults for new APIs. In an existing project, follow the conventions it already has, even when they differ from these.

Stack choices (Hono, Zod, OTel) come from the `tech-stack` skill. A Go, Rust or Python API follows the same conventions with the libraries in `go-stack`, `rust-stack` or `python-stack`. Look up current docs with `find-docs` before you write setup code. Do not rely on memory for API details.

Load a reference when the task needs it:

- [references/realtime.md](references/realtime.md): WebSocket, SSE, outbound webhooks.
- [references/client.md](references/client.md): Kubb client generation, Turbo task, CI checks.

## Contract

- Code first. Define every route with `@hono/zod-openapi` (`createRoute`). The route definition is the spec. In Go use huma, in Rust utoipa, in Python FastAPI.
- The language of the main API owns the contract:
  - TypeScript: Zod in `packages/contracts` is the source. Go and Rust payload types are generated from it: `z.toJSONSchema(schema, { target: "draft-07" })` writes `gen/schema/`, then `go-jsonschema` writes `gen/go/`, `cargo typify` writes `gen/rust/` and `datamodel-code-generator` writes `gen/python/`.
  - Go, Rust or Python: the API's structs or Pydantic models are the source. Job and event payloads are registered as spec components even when no route uses them, so every consumer generates from the one spec.
  - Cross-field rules and Zod refinements do not survive JSON Schema. They run on the server only.
- Serve the spec at `GET /openapi.json` and docs at `/docs` with Scalar (`@scalar/hono-api-reference`). Make both public only when the project has third-party consumers. Otherwise, serve them in development only.
- `operationId`: camelCase `verbNoun`, unique, stable within a version. Examples: `listOrders`, `getOrder`, `createOrder`, `updateOrder`, `replaceOrder`, `deleteOrder`, `cancelOrder`. Kubb derives function and hook names from it.
- Every route has a `summary`, one `tags` entry per resource, and documented error responses.

## URLs and versioning

- Plural nouns in kebab-case: `/order-items`.
- Nest at most one level: `/orders/{id}/items`.
- Actions that are not CRUD use a verb sub-resource: `POST /orders/{id}/cancel`.
- No trailing slash.
- Prefix with `/v1`. Within a version, make additive changes only. A breaking change needs a new major version. CI enforces this with `oasdiff breaking` (see `references/client.md`).

## Methods and status codes

Follow the HTTP semantics strictly.

| Method | Use | Success |
|--------|-----|---------|
| `GET` | Read. No side effects. | `200` |
| `POST` | Create, or run an action. | `201` with `Location` for a create; `200`/`202`/`204` for an action |
| `PUT` | Replace the full resource. Idempotent. Only where full replacement makes sense. | `200`/`204`; `201` if it created the resource at a client-chosen URI |
| `PATCH` | Partial update with JSON Merge Patch (RFC 7396, `application/merge-patch+json`). | `200` |
| `DELETE` | Delete. | `204` |

`HEAD` and `OPTIONS` come from Hono and the CORS middleware.

| Code | When |
|------|------|
| `400` | Malformed request (bad JSON, wrong type at parse) |
| `401` | No valid credentials |
| `403` | Authenticated but not allowed |
| `404` | Not found, or exists but the caller may not see it |
| `405` | Wrong method. Send an `Allow` header. |
| `406` | Cannot satisfy `Accept` |
| `409` | Conflict with current state |
| `412` / `428` | ETag mismatch / `If-Match` missing (only where ETags are on) |
| `415` | Wrong `Content-Type` |
| `422` | Validation failed. Add an `errors[]` extension: `{ path, message }`. |
| `429` | Rate limited. Send `Retry-After`. |

ETags: only on resources that several users edit at the same time. Return `ETag` on `GET` and require `If-Match` on `PUT`, `PATCH` and `DELETE`.

## Bodies

- JSON in camelCase. Same names as the TypeScript and Drizzle fields.
- No envelope. A single resource is returned bare. A list is `{ data: [...], nextCursor: string | null }`.
- IDs: raw CUID2 strings, no type prefix.
- Timestamps: ISO 8601 in UTC, `2026-11-21T10:00:00Z`.
- Plain dates: `YYYY-MM-DD` on the wire (OpenAPI `format: date`). Show them as `DD-MM-YYYY` or in the user's locale in the UI, never on the wire.
- Money: integer minor units plus an ISO 4217 `currency`: `{ amount: 1999, currency: "GBP" }`.

## Lists

- Cursor pagination: `?limit=&cursor=`. Use offset (`?page=&pageSize=` with a total) only for admin tables that need to jump to a page.
- Filters: flat params for equality, `?status=open&customerId=…`.
- Ranges: explicit params, `?createdAfter=&createdBefore=`, `?priceMin=&priceMax=`. No bracket (`deepObject`) params; generated clients do not serialize them reliably.
- Sort: `?sort=-createdAt,name` (a `-` prefix means descending).
- Search: `?q=`.
- Use a filter DSL (Google AIP-160) only when a project needs queries that users build themselves, such as a report builder.

## Errors

RFC 9457 `application/problem+json`:

```json
{
  "type": "about:blank",
  "title": "Order cannot be cancelled",
  "status": 409,
  "detail": "Order is already shipped.",
  "instance": "<request id>",
  "code": "order_not_cancellable"
}
```

- `code` is the machine-readable error. Clients branch on `code`, never on `title` or `detail`.
- `type` is `about:blank`. When a project has third-party consumers, use dereferenceable URIs (`https://<domain>/problems/order-not-cancellable`) instead.
- `instance` is the request ID, so an error report leads to the trace.
- Validation failures: `422` with `errors: [{ path, message }]`.
- Hook `@hono/zod-openapi`'s `defaultHook` and the app `onError` so every error, including validation, uses this shape.

## Cross-cutting

- **Idempotency:** require an `Idempotency-Key` header on a `POST` that moves money or has external side effects (email, charge). Accept it on other `POST`s. Store the key with the response and replay the response on retry.
- **Auth:** the library is a per-project choice. Your own apps use sessions (a cookie on web, a bearer token on mobile). Third parties use API keys, sent as `Authorization: Bearer`. Add API keys only when a project has third-party consumers.
- **Tracing:** accept and propagate W3C `traceparent` (OTel does this). Return `X-Request-Id`. When the client does not send one, use the trace ID. What goes on the request's wide event is in the `o11y-standards` skill.
- **Rate limits:** IETF `RateLimit` and `RateLimit-Policy` headers, plus `Retry-After` on `429`. Whether and how to limit is a per-project decision.
- **CORS:** an explicit origin allowlist from env. Allow credentials only for your own origins. Never `*` with credentials. Allow the request headers `Idempotency-Key`, `X-Request-Id`, `X-PostHog-Session-ID`, `X-PostHog-Distinct-ID`, `X-Client-Version` and `X-Client-Platform`. Expose `X-Request-Id`, `Location`, `Retry-After`, `ETag` and the `RateLimit` headers.
- **Health:** `GET /health` for liveness (checks no dependencies) and `GET /ready` for readiness (pings the DB). Both sit outside `/v1` and are left out of the spec.
