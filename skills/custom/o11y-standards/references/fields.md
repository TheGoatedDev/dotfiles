# Event fields

Check the current OpenTelemetry semantic conventions before you use a `http.*`, `db.*`, `user.*` or `messaging.*` name. The names below were current when this file was written.

## Baseline fields

Every event carries the fields of its kind. Middleware and the `withEvent` wrapper set them; handlers do not.

| Group | Fields |
|-------|--------|
| Service (resource) | `service.name`, `service.version` (the commit SHA), `deployment.environment.name` |
| Request | Semconv `http.*`, `http.route`, `app.request.id` (the `X-Request-Id` value), `app.api.operation_id`, `app.slo.class` |
| Identity | `user.id`, `app.org.id` (tenant), `app.auth.method` (`session` or `api_key`), `app.api_key.id` |
| Account context | `app.subscription.plan`, `app.subscription.trial`, `app.user.created_at` |
| Feature flags | `app.feature_flag.<key>` = the variant evaluated in this unit of work |
| Client link | `app.posthog.session_id`, `app.posthog.distinct_id`, `app.client.version`, `app.client.platform` |
| Outcome | `http.response.status_code`, span status, `error.type`, `app.error.code`, `app.timeout` |
| Rollups | `app.db.query_count`, `app.db.duration_ms`, `app.http_client.call_count`, `app.http_client.duration_ms` |

When the client sends no `X-Request-Id`, the request ID is the trace ID. One value then finds the event, the trace and the problem+json `instance`.

Other units of work:

| Unit | Fields |
|------|--------|
| Job run | `app.job.name`, `app.job.id`, `app.job.attempt`, `app.job.will_retry`, `app.job.queue_delay_ms`, `app.job.age_ms`, `app.job.deadline_ms` |
| Cron run | `app.cron.name`, `app.cron.scheduled_at` |
| Webhook delivery | `app.webhook.id`, `app.webhook.event_type`, `app.webhook.endpoint_id`, `app.webhook.attempt`, `app.webhook.will_retry`, `app.webhook.response_status`, `app.webhook.age_ms` |
| WebSocket connection | `app.ws.messages_in_count`, `app.ws.messages_out_count`, `app.ws.close_code` |
| WebSocket message | `app.ws.message_type`, `app.ws.message_id` |
| SSE stream | `app.sse.events_out_count`, `app.sse.resumed` |

Job runs, cron runs, webhook deliveries and WebSocket messages also carry the Identity fields, and `app.request.id` when a request caused them.

## Business fields

Handlers add these with `event.set()`:

- The ID of every entity the unit of work loads or writes: `app.order.id`, `app.customer.id`.
- Key facts about those entities: `app.order.total_minor`, `app.order.currency`, `app.order.item_count`, `app.order.status`.
- Every decision: `app.cache.hit`, `app.checkout.payment_provider`, `app.retry_count`, `app.idempotency.replayed`.

## Value rules

- Values are primitives or arrays of primitives. Flatten an object into dotted keys. Never store a JSON string.
- Omit a field when its value is unknown. No `null`, no empty string.
- Put the unit in the name: `_ms` for durations, `_minor` for money, `_bytes`, `_count`. Timestamps are ISO 8601 UTC strings and end in `_at`.
- Booleans are booleans, not `"true"`.
- An unbounded array becomes a count plus the first few values: `app.order.item_count` and `app.order.item_ids` (first 10).
- Keep enum values lowercase snake_case: `app.auth.method = "api_key"`.

## Limits

The SDK drops attributes after 128 per span by default. Set these in every service:

```
OTEL_SPAN_ATTRIBUTE_COUNT_LIMIT=512
OTEL_ATTRIBUTE_VALUE_LENGTH_LIMIT=2048
```

## Field registry

One file in `packages/telemetry` declares every `app.*` key and its value type. `event.set()` accepts only those keys.

```ts
// packages/telemetry/src/fields.ts
export interface EventFields {
  'user.id': string
  'app.org.id': string
  'app.subscription.plan': 'free' | 'pro' | 'team'
  'app.order.id': string
  'app.order.total_minor': number
  [flag: `app.feature_flag.${string}`]: string | boolean
}
```

- To add a field, add a line to this file in the same change.
- Before you add a key, search the file for an existing key with the same meaning. Two names for one thing make every query miss data.
- Do not rename or change the type of a key that is in production. Add a new key and remove the old one after the retention period.
