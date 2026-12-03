# Implementation

All of this lives in a shared `packages/telemetry`. The code below is a sketch. Check the installed Effect docs (`node_modules/effect/ai-docs/src/08_observability/`) and the OpenTelemetry JS docs with `find-docs` before you write it.

Effect spans reach OpenTelemetry through `OtelTracer.layerGlobal` (`@effect/opentelemetry`), so they share the SDK's provider, processors and exporter with any auto-instrumented library.

## The event helper

Each unit of work provides its root span as a `RootSpan` service. `event.set()` reads it, so it works at any call depth without passing a parameter. Code that sets event fields must run inside a unit of work; the `RootSpan` requirement makes that a type error otherwise.

```ts
import { Context, Effect, Tracer } from 'effect'
import type { EventFields } from './fields'

export class RootSpan extends Context.Service<RootSpan, Tracer.Span>()('telemetry/RootSpan') {}

export const event = {
  set: (fields: Partial<EventFields>) =>
    Effect.gen(function* () {
      const root = yield* RootSpan
      for (const [key, value] of Object.entries(fields)) root.attribute(key, value)
    }),
}
```

## HTTP middleware

- `HttpMiddleware.tracer` starts the server span. Add one global middleware after it that takes `Effect.currentSpan` as the root and provides `RootSpan` to the rest of the request.
- In that middleware: set the Request, Identity, Account, Client link and feature flag fields as they become known. Set `app.slo.class` (default `standard`).
- On exit (`Effect.onExit`): set `app.error.code`, `error.type` and `app.timeout` before the tracer ends the span. Attributes set after the span ends are dropped.
- A request must produce one server span. If the Node HTTP auto-instrumentation also creates one, disable it for the Effect server.
- `HttpMiddleware.tracer` marks only `5xx` responses as failed. Check that a declared `4xx` problem leaves the span status unset.
- A request timeout sets `app.timeout: true` and ends the event at the timeout.

## Other units of work

Jobs, cron runs, webhook deliveries, WebSocket messages and SSE streams have no middleware that starts a span for them. Wrap each in one function:

```ts
export const withEvent = <A, E, R>(
  name: string,
  fields: Partial<EventFields>,
  effect: Effect.Effect<A, E, R | RootSpan>,
  links: ReadonlyArray<Tracer.SpanLink> = [],
) =>
  Effect.gen(function* () {
    const span = yield* Effect.currentSpan
    for (const [key, value] of Object.entries(fields)) span.attribute(key, value)
    return yield* Effect.provideService(effect, RootSpan, span)
  }).pipe(Effect.withSpan(name, { root: true, links }))
```

Effect ends the span with the exit: a failure or defect sets status `ERROR` and records the cause. Check the exported span once in the telemetry test.

Span names: `job <name>`, `cron <name>`, `webhook deliver <event type>`, `ws message <type>`, `ws connection`, `sse stream <route>`.

A WebSocket connection or SSE stream exports its event only when it closes. That is accepted. The per-message events give the live picture. Add periodic snapshot events only when a project has units of work that live longer than its debugging window.

## Rollups

A custom OpenTelemetry `SpanProcessor` writes the rollups. Effect spans do not carry OpenTelemetry context keys, so key the roots by trace:

- `onStart(span)`: if the span has no local parent, record it as the root for its trace ID.
- `onEnd(span)`: if the span is a DB client span (`db.system.name` set), add 1 to `app.db.query_count` and its duration to `app.db.duration_ms` on the root. Do the same for outbound HTTP client spans with `app.http_client.*`. When the root itself ends, forget the trace ID.

Keep the counters in an object stored next to the root span, and call `root.setAttribute()` on each update. The root is still open while its children end.

## Async links

- When you enqueue a job or create a webhook event, inject the trace context into the payload with `propagation.inject(context.active(), carrier)`. Also store `app.request.id`, `user.id` and `app.org.id`.
- The worker extracts the context, turns it into an Effect span link (`Tracer.externalSpan` or the `@effect/opentelemetry` helper), and passes it to `withEvent`. The run is a new trace.

## Client link

- The `HttpApiClient` (see `api-standards`) sets these request headers from the PostHog SDK: `X-PostHog-Session-ID`, `X-PostHog-Distinct-ID`. The apps also send `X-Client-Version` and `X-Client-Platform`.
- The middleware copies them to `app.posthog.session_id`, `app.posthog.distinct_id`, `app.client.version` and `app.client.platform`. These headers are untrusted. Never use them for authentication or authorization.
- The CORS configuration must allow these request headers and expose `X-Request-Id`.
- When an API call fails, the client reads `X-Request-Id` from the response and attaches it to the PostHog exception as `request_id`.

## Privacy in the instrumentation config

- HTTP spans (`HttpMiddleware.tracer`, `HttpClient`): capture only the allowlisted headers (`user-agent`, `content-type`, `content-length`). Check which headers the installed version records and redact the rest.
- Effect SQL spans record `db.query.text`. Check that it holds the parametrized statement and never parameter values. For any `pg` auto-instrumented client (Better Auth), keep `enhancedDatabaseReporting: false`.
- Do not record the client IP (`client.address`) unless the project decides to.

## Flush and shutdown

- Export with `BatchSpanProcessor`.
- Run the server with `Layer.launch` and `NodeRuntime.runMain`, which interrupt on `SIGTERM` and run finalizers. Call `sdk.shutdown()` in a finalizer of the outermost Layer, so the buffer flushes after the last unit of work ends.
- Resource attributes come from env: `OTEL_SERVICE_NAME`, and `OTEL_RESOURCE_ATTRIBUTES=service.version=<commit SHA>,deployment.environment.name=<env>`.

## Sampling

- Default: keep 100%. No sampling.
- Add sampling only when the bill of a project requires it. Then use tail sampling in an OpenTelemetry Collector: keep every error, every slow unit of work, and a percentage of the rest.
- Record the rate on the event as `app.sample_rate` (keep 1 in N), so counts can be weighted back.
- Never use head sampling. It drops errors before it knows they are errors.

## Test

Each service has one test with `InMemorySpanExporter`. It asserts:

- A request emits exactly one root event with the baseline fields.
- A `4xx` has `app.error.code` and no `ERROR` status.
- A thrown error has `ERROR` status, an exception event, and `error.type`.
- `event.set()` called inside an `Effect.fn` child span writes to the root.

Do not write attribute tests for each route.

## Backend checklist

The backend is a per-project choice. It must:

- Filter and group by any attribute, including high-cardinality ones, with no index or schema declared in advance.
- Keep raw events. No pre-aggregation.
- Answer queries in seconds.
- Accept plain OTLP.
- Show deploys, or filter and group by `service.version`.
- Keep events for 30 days or more.
- Run the SLO burn-rate queries in `slo.md` as alerts.
