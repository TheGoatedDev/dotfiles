---
name: o11y-standards
description: Use when adding or reviewing instrumentation, logging, tracing, metrics, alerts, dashboards or SLOs, when adding a route or background job (for its event fields), or when choosing a telemetry backend. Defines the user's observability conventions based on wide events (one OpenTelemetry root span per unit of work, typed field registry, privacy allowlist, SLOs with burn-rate alerts). Also when the user says "observability", "o11y", "wide event", "logging" or "telemetry".
---

# Observability standards

Defaults for new projects. In an existing project, follow the conventions it already has, even when they differ from these.

The model is wide events: for each unit of work, a service emits one event with every fact you could later want to filter or group by. Background: <https://boristane.com/blog/observability-wide-events-101/>.

Stack choices (OpenTelemetry SDK, Effect tracing through `@effect/opentelemetry`, Effect `Logger`, OTLP, PostHog) come from the `tech-stack` skill. Look up current docs with `find-docs` before you write setup code. Do not rely on memory for API details or semantic convention names.

Load a reference when the task needs it:

- [references/fields.md](references/fields.md): baseline fields, naming, value rules, limits, the field registry.
- [references/implementation.md](references/implementation.md): the `packages/telemetry` helper, middleware, rollups, async links, client link, sampling, tests, backend checklist.
- [references/slo.md](references/slo.md): SLIs, targets, burn-rate alerts, error budget policy, runbooks.

## The wide event

- The wide event is the OpenTelemetry root span of the unit of work. There is no separate log line with the same data.
- A service emits exactly one event for each unit of work:

| Unit of work | Events |
|--------------|--------|
| HTTP request | One per request per service |
| Background job | One per run (each retry is a run) |
| Cron | One per run |
| Outbound webhook | One per delivery attempt |
| WebSocket | One per connection, plus one per inbound message that does real work |
| SSE | One per stream |

- Code adds fields with `yield* event.set({...})` from `packages/telemetry`. The helper always writes to the root span, from any depth, because the unit of work provides the root span as a service. Do not use `Effect.annotateCurrentSpan` or `trace.getActiveSpan()` for event fields: the current span is often a child (`Effect.fn` makes one per call), and the field lands on the wrong span.
- Scope: server side. Browser and mobile telemetry stay in PostHog. The server event carries link fields (PostHog session and distinct ID, client version) so you can go from a session replay to the trace.

## What to put on it

Add every ID you load and every decision you take: entity IDs, plan, feature flag variants, cache hit or miss, the branch chosen, retry counts, item counts. High cardinality is the point. See `references/fields.md` for the baseline fields that every event carries.

A new route or job is not done until it sets its business fields through `event.set()`. Reviewers check this.

## Logs, metrics and child spans

- **Logs:** use Effect's `Logger` only outside a unit of work: process startup, shutdown, configuration errors. Inside a unit of work, do not log. Add a field to the event instead.
- **Metrics:** no custom application metrics. Derive rates, latencies and counts from events. Metrics come only from the runtime and the infrastructure (process, HTTP server, DB pool). Add a custom metric only when the backend cannot aggregate events cheaply enough for an alert.
- **Child spans:** keep the spans that Effect creates for DB queries (Effect SQL), outbound HTTP calls (`HttpClient`) and use cases (`Effect.fn`), and the ones auto-instrumentation creates for libraries outside Effect. They give the waterfall. The root event also carries rollups (`app.db.query_count`, `app.db.duration_ms`, `app.http_client.call_count`, `app.http_client.duration_ms`), so one query answers "which requests ran 50 queries".
- **Manual child spans:** only for a business step whose own duration matters.

## Naming

- Use OpenTelemetry semantic conventions for everything they cover: `http.request.method`, `http.response.status_code`, `http.route`, `user.id`, `db.*`, `error.type`.
- Custom fields are lowercase, dot-namespaced and snake_case, under the `app.` prefix: `app.order.id`, `app.subscription.plan`.
- Every `app.*` key is declared once in the typed field registry. A key that is not in the registry does not type-check.

## Privacy

Allowlist, never denylist. Telemetry backends are usually third parties.

- People are identified by ID only. No email, name, phone number or address.
- No request or response bodies.
- No `Authorization` header, cookies, tokens, API keys or secrets. No environment dump.
- Headers only from a fixed list: `user-agent`, `content-type`, `content-length`.
- DB statements are parametrized. Never record parameter values.
- Client IP is off by default.

## Errors

- `5xx` or an unhandled exception: call `span.recordException(err)`, set span status `ERROR`, set `error.type` to the error class.
- `4xx`: leave the span status unset (the semantic convention for server spans). Set `error.type` and `app.error.code` (the problem+json `code` from `api-standards`), so client errors stay queryable.
- No separate `outcome` field. The status code and the span status carry it.
- A failed job run has status `ERROR`, with `app.job.attempt` and `app.job.will_retry`.
- An error inside a unit of work is never a log line.

## Async work

A request that enqueues a job puts the trace context in the job payload. The job run starts a new trace with a span link to the enqueuing span. It copies `app.request.id`, `user.id` and `app.org.id` to its own event. Webhook deliveries and cron runs follow the same rule.

## Alerts

- An alert is a query over events, on a symptom that users see (error rate, latency). Never alert on a cause inside a request path, and never on log text. Cause-based alerts (disk full, certificate expiry) are infrastructure alerts.
- Request-path alerts are SLO burn-rate alerts. See `references/slo.md`.
- Every alert links to the query that fired it and to its runbook.
