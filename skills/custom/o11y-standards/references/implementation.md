# Implementation

All of this lives in a shared `packages/telemetry`. The code below is a sketch. Check the current OpenTelemetry JS docs with `find-docs` before you write it.

## The event helper

The middleware stores the root span in the OpenTelemetry context. `event.set()` reads it from there, so it works at any call depth without passing a parameter.

```ts
import { context, createContextKey, trace, type Span } from '@opentelemetry/api'
import type { EventFields } from './fields'

const ROOT = createContextKey('app.root_span')

export const event = {
  set(fields: Partial<EventFields>) {
    const span = context.active().getValue(ROOT) as Span | undefined
    span?.setAttributes(fields)
  },
}

export const withRoot = <T>(span: Span, fn: () => T) =>
  context.with(context.active().setValue(ROOT, span), fn)
```

## HTTP middleware

- Register it as the first Hono middleware, after the OTel instrumentation has started the server span.
- At the start: take `trace.getActiveSpan()` as the root, wrap `next()` in `withRoot`, set the Request, Identity, Account, Client link and feature flag fields as they become known. Set `app.slo.class` (default `standard`).
- In a `finally`: set `app.error.code`, `error.type` and `app.timeout`. Attributes set after the span ends are dropped, so outcome fields go on before the instrumentation ends the span.
- A request must produce one server span. If both the Node HTTP instrumentation and `@hono/otel` create one, keep one of them.
- A request timeout sets `app.timeout: true` and ends the event at the timeout.

## Other units of work

Jobs, cron runs, webhook deliveries, WebSocket messages and SSE streams have no instrumentation that starts a span for them. Wrap each in one function:

```ts
export function withEvent<T>(name: string, fields: Partial<EventFields>, fn: () => Promise<T>, links: Link[] = []) {
  return tracer.startActiveSpan(name, { root: true, links }, (span) =>
    withRoot(span, async () => {
      span.setAttributes(fields)
      try {
        return await fn()
      } catch (err) {
        span.recordException(err as Error)
        span.setStatus({ code: SpanStatusCode.ERROR })
        throw err
      } finally {
        span.end()
      }
    }),
  )
}
```

Span names: `job <name>`, `cron <name>`, `webhook deliver <event type>`, `ws message <type>`, `ws connection`, `sse stream <route>`.

A WebSocket connection or SSE stream exports its event only when it closes. That is accepted. The per-message events give the live picture. Add periodic snapshot events only when a project has units of work that live longer than its debugging window.

## Rollups

A custom `SpanProcessor` writes the rollups:

- `onStart(span, parentContext)`: read the root span from `parentContext` with the `ROOT` key and remember it for this span ID.
- `onEnd(span)`: if the span is a DB client span, add 1 to `app.db.query_count` and its duration to `app.db.duration_ms` on the root. Do the same for outbound HTTP client spans with `app.http_client.*`. Then forget the span ID.

Keep the counters in an object stored next to the root span, and call `root.setAttribute()` on each update. The root is still open while its children end.

## Async links

- When you enqueue a job or create a webhook event, inject the trace context into the payload with `propagation.inject(context.active(), carrier)`. Also store `app.request.id`, `user.id` and `app.org.id`.
- The worker extracts the context, takes its span context, and passes it to `withEvent` as a link. The run is a new trace.

## Client link

- The generated API client (`packages/api-client`, see `api-standards`) sets these request headers from the PostHog SDK: `X-PostHog-Session-ID`, `X-PostHog-Distinct-ID`. The apps also send `X-Client-Version` and `X-Client-Platform`.
- The middleware copies them to `app.posthog.session_id`, `app.posthog.distinct_id`, `app.client.version` and `app.client.platform`. These headers are untrusted. Never use them for authentication or authorization.
- The CORS configuration must allow these request headers and expose `X-Request-Id`.
- When an API call fails, the client reads `X-Request-Id` from the response and attaches it to the PostHog exception as `request_id`.

## Privacy in the instrumentation config

- HTTP instrumentation: capture only the allowlisted headers (`user-agent`, `content-type`, `content-length`).
- `pg` instrumentation: keep parameter capture off (`enhancedDatabaseReporting: false`).
- Do not record the client IP (`client.address`) unless the project decides to.

## Flush and shutdown

- Export with `BatchSpanProcessor`.
- On `SIGTERM`, stop accepting work, then call `sdk.shutdown()` before the process exits, so the buffer flushes.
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
- `event.set()` called inside a child span writes to the root.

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
