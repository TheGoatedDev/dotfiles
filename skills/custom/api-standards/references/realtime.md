# Realtime and webhooks

The rules in `SKILL.md` (auth, `/v1`, problem+json, camelCase, IDs, dates) apply here too.

## WebSocket

- Path is versioned: `/v1/ws`. Use Hono's WebSocket helper for the runtime.
- Authenticate on upgrade with the session cookie or a bearer token. Reject before the upgrade with `401`/`403`.
- Messages are JSON: `{ type, id?, data }`.
  - `type` names the message (`order.updated`, `subscribe`).
  - `id` correlates a request with its reply when the client expects one.
- Define messages as a Zod discriminated union on `type` in a shared package. Validate every incoming message. The shared union is the contract; no AsyncAPI document.
- Errors: `{ type: "error", id?, data: <problem+json> }`.
- The server sends pings and closes connections that do not answer.
- Additive changes only within `/v1`: new message types and new optional fields.

## SSE

- Use Hono `streamSSE`.
- Every event has an `event:` name and a JSON `data:` payload.
- Send `id:` where replay makes sense, so clients can resume with `Last-Event-ID`.
- AI token streams follow the Vercel AI SDK's stream protocol instead of these rules.

## Outbound webhooks

- Follow the Standard Webhooks spec (standardwebhooks.com). Sign with the `standardwebhooks` library.
  - Headers: `webhook-id`, `webhook-timestamp`, `webhook-signature` (HMAC).
  - Receivers reject old timestamps and repeated `webhook-id`s.
- Payload: `{ type: "order.created", timestamp, data }`. `type` is `resource.pastTenseVerb`.
- Retry failed deliveries (non-2xx or timeout) with exponential backoff. Disable an endpoint after repeated failures and tell its owner.
- One signing secret per endpoint. Support rotation by signing with both secrets during the overlap.
- Additive changes only to an event type's payload. A breaking change needs a new event type.
