# API client

Your own web and mobile apps call the API through `HttpApiClient`, built from the `Api` definition in `packages/contracts`. There is no codegen step: the contract is TypeScript, so a renamed endpoint or changed schema fails the client build.

Read the installed Effect docs (`node_modules/effect/ai-docs/src/51_http-server/`) before you write the client.

## Client

- Define an `ApiClient` service with `HttpApiClient.make(Api, { transformClient })` and `FetchHttpClient.layer`. Fetch works in the browser, Node and React Native.
- `transformClient` sets the base URL and applies `HttpClient.retryTransient` for idempotent calls.
- Build one `ManagedRuntime` for the client Layer per app.
- TanStack Query stays the cache. A `queryFn` or `mutationFn` runs the call: `runtime.runPromise(ApiClient.use((c) => c.orders.list({ query })))`. Pass the query's `signal` so a cancelled query interrupts the fiber.
- Wrap calls in small hooks per resource (`useOrders`, `useCreateOrder`) in the app. Do not add a third-party Effect-for-Query package unless it supports the pinned Effect version.
- In the SPA, import by deep path (`effect/Effect`, `effect/Schema`, `effect/http-api/...`) to keep the bundle small.

## Request headers

Use `transformClient` (`HttpClient.mapRequest`) to send `X-PostHog-Session-ID` and `X-PostHog-Distinct-ID` (from the PostHog SDK), `X-Client-Version` and `X-Client-Platform` on every call. On a failed call, attach the response's `X-Request-Id` to the PostHog exception as `request_id`. The `o11y-standards` skill uses these to link sessions to traces.

## Spec export

- A script in `packages/contracts` writes `OpenApi.fromApi(Api)` to `packages/contracts/openapi.json`. It imports the contract only, never the server.
- A Turbo `generate` task runs it. Commit the output, so PR diffs show contract changes.

## CI

1. Run `generate`, then fail if `git diff --exit-code packages/contracts/openapi.json` shows a change.
2. Run `oasdiff breaking <spec on main> <spec on branch> --fail-on ERR`. Fail on breaking changes inside `/v1`.

## Third-party consumers (Kubb)

Only when someone outside the monorepo calls the API, or you call a third-party API whose spec you do not control:

- Generate with Kubb from `openapi.json` into `packages/api-client`: `plugin-ts`, `plugin-fetch`, and `plugin-react-query` if it is a React consumer. Check current Kubb docs (kubb.dev); plugin options change between majors.
- For a third-party API, add `plugin-zod` with the client `validator` option, or decode responses with Effect Schema.
