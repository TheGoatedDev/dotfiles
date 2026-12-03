# Realtime and webhooks

The rules in `SKILL.md` (auth, `/v1`, problem+json, camelCase, IDs, dates) apply here too. Every message and payload schema lives in `packages/contracts`.

Effect's socket and streaming APIs are `@stability unstable`. Read the installed docs (`node_modules/effect/`) and use `find-docs` for the exact calls before you write them.

## WebSocket

- Path is versioned: `/v1/ws`. Upgrade the request with Effect's HTTP server socket support (`effect/http`), and handle messages as a `Stream`.
- Authenticate on upgrade with the session cookie or a bearer token. Reject before the upgrade with `401`/`403`.
- Messages are JSON: `{ type, id?, data }`.
  - `type` names the message (`order.updated`, `subscribe`).
  - `id` correlates a request with its reply when the client expects one.
- Define messages as an Effect Schema tagged union on `type` in `packages/contracts`. Decode every incoming message. The shared union is the contract; no AsyncAPI document.
- Errors: `{ type: "error", id?, data: <problem+json> }`.
- The server sends pings and closes connections that do not answer.
- Additive changes only within `/v1`: new message types and new optional fields.
- Consider `effect/rpc` over a socket only when both ends are your own apps and you want typed request/reply without hand-written messages.

## SSE

- Respond with a `Stream` encoded as `text/event-stream`, through the SSE support in `effect/http`.
- Every event has an `event:` name and a JSON `data:` payload, encoded with its schema from `packages/contracts`.
- Send `id:` where replay makes sense, so clients can resume with `Last-Event-ID`.
- AI token streams follow the Vercel AI SDK's stream protocol instead of these rules.

## Outbound webhooks

- Follow the Standard Webhooks spec (standardwebhooks.com). Sign with the `standardwebhooks` library.
  - Headers: `webhook-id`, `webhook-timestamp`, `webhook-signature` (HMAC).
  - Receivers reject old timestamps and repeated `webhook-id`s.
- Payload: `{ type: "order.created", timestamp, data }`. `type` is `resource.pastTenseVerb`. Schema in `packages/contracts`.
- Deliver from a pg-boss job. Retry failed deliveries (non-2xx or timeout) with exponential backoff. Disable an endpoint after repeated failures and tell its owner.
- One signing secret per endpoint. Support rotation by signing with both secrets during the overlap.
- Additive changes only to an event type's payload. A breaking change needs a new event type.
