---
name: architecture-standards
description: Use when starting a backend app, adding a backend module, use case, port, adapter, contract, event or job, making one module call another, or reviewing backend structure. Defines the user's backend architecture as a menu of patterns (modules with layers, packages/contracts, ports at I/O, awilix scopes, neverthrow Results, reads that skip the domain, dependency-cruiser), loosely based on Herberto Graça's Explicit Architecture. Also when the user says "architecture", "hexagonal", "ports and adapters", "clean architecture" or "DDD".
---

# Architecture standards

Backend architecture for the Hono API. Loosely based on [Explicit Architecture](https://herbertograca.com/2017/11/16/explicit-architecture-01-ddd-hexagonal-onion-clean-cqrs-how-i-put-it-all-together/).

This is a menu, not a rulebook. Each pattern says when to use it and when to skip it.

- **Prefer:** the default. Follow it unless the "skip when" applies or the project already does something else.
- **Consider:** reach for it when its "use when" applies. Otherwise leave it out.

In an existing project, follow its conventions. Bring in these patterns only for new modules or a module that is being rewritten anyway.

Libraries come from `tech-stack`. Endpoint conventions come from `api-standards`. Telemetry comes from `o11y-standards`. Look up current awilix, neverthrow, Drizzle and dependency-cruiser docs with `find-docs` before you write code.

Load a reference when the task needs it:

- [references/layout.md](references/layout.md): folder tree and a sketch of each piece (contract, domain, port, adapter, use case, query, route, wiring, unit of work, test, job).
- [references/boundaries.md](references/boundaries.md): dependency-cruiser rules.

## Prefer

### Modules, then layers

- Use when: always, for backend code in `apps/api`.
- Package by bounded context first: `apps/api/src/modules/<context>/`. Inside, split by layer: `domain/`, `application/`, `infrastructure/`.
- Skip the layer folders for a tiny module (a few CRUD endpoints, no rules). Keep its files flat. Split into layers when it gains real rules.
- `apps/api/src/shared-kernel/` holds only ID types and the base error type. Keep it small.

### Dependencies point inward

- Use when: always, in a layered module.
- `infrastructure` imports `application` and `domain`. `application` imports `domain` and its own ports. `domain` imports only `domain`, `shared-kernel` and `neverthrow`.
- dependency-cruiser enforces this in CI. See `references/boundaries.md`.

### Contracts in `packages/contracts`

- Use when: a schema crosses a process or module boundary.
- `packages/contracts` holds every such schema: `@hono/zod-openapi` route definitions (`createRoute`), request and response schemas, problem codes, event schemas between modules, job payloads, outbound webhook payloads, WebSocket and SSE messages.
- It imports only `zod` and `@hono/zod-openapi`. It never imports from `apps/*`.
- The API implements the routes (`app.openapi(route, handler)`). The SPA uses the shared Zod schemas for forms and the Kubb client generated from the spec (`api-standards`).
- Skip for types that stay inside one module.

### Ports only at real I/O

- Use when: the dependency is I/O and a test wants a fake, or you may swap the implementation (database, mail, storage, queue, external API).
- Define the port as a TypeScript interface in `application/ports.ts`. Shape it to what the use case needs (`orders.findById(id)`), not to the tool's API.
- Put the adapter (a factory function) in `infrastructure/`.
- Skip for pure libraries, and for I/O no test will fake. Use those directly from the adapter.
- No port on the driving side. Routes and job workers resolve use cases and call them.

### awilix for wiring

- Use when: always. One container, no hand wiring beyond registration.
- `createContainer({ injectionMode: 'PROXY', strict: true })`. Register factory functions (`asFunction(makePlaceOrder)`), not classes.
- Root container: singletons only (DB pool, config, mail client, pg-boss).
- `container.createScope()` per HTTP request and per job. Scoped: unit of work, repositories, use cases.
- Each module exports `register<Context>(container)` from `index.ts`. `apps/api/src/main.ts` calls them all.
- `strict: true` rejects a singleton that depends on something scoped. If you hit that error, the dependency belongs in the scope.

### Domain in plain TypeScript

- Use when: a module has rules, invariants or state transitions.
- Entities and value objects are plain types plus functions. Domain errors are tagged objects: `{ type: 'order_empty' }`, as a union per module.
- A rule that can fail returns `Result<T, DomainError>` from neverthrow. It never throws for an expected failure and never does I/O.
- Skip the domain layer for a CRUD module with no rules.

### Use cases return `ResultAsync`

- Use when: a write, or anything with a rule.
- One factory per use case in `application/`: `makePlaceOrder({ orderRepository, unitOfWork })` returns `(input) => ResultAsync<Output, PlaceOrderError>`.
- Chain steps with `safeTry` (async generator, `yield*` on each Result) or `andThen`.
- The error type is a union of the domain errors the use case can return, so a caller handles each one.

### Reads skip the domain

- Use when: a read only returns data.
- A query function runs SQL and returns the response shape from `packages/contracts`. No repository, no entity, no Result unless it can fail in an expected way.
- Skip when the read must apply a domain rule (a computed status, a permission check). Then go through the domain.

### Modules talk through `index.ts`

- Use when: one module needs another module's data or action.
- Import only from the other module's `index.ts`. It exports the registration function, public query functions and use case types, nothing else.
- For side effects in another module, consider events (below).

### Each module writes its own tables

- Use when: always.
- A module writes only to its own tables. It may read other modules' tables, but prefer their public query functions.
- One Postgres schema is fine. Move to a schema per module only when a module becomes its own service.

### Expected failures are Results, the rest throws

- Use when: always.
- Expected failures (not found, invalid state, rule broken) are `Err` values. Unexpected failures (DB down, bug) throw, and the app `onError` turns them into `500` problem+json.
- The route handler matches the Result: `Ok` to the success response, each `Err` to its problem+json (`code`, status) per `api-standards`. One `toProblem(error)` map per module.
- Adapters throw on infrastructure failure. Do not wrap every query in `ResultAsync.fromPromise`; do it only where a caller can act on the failure.
- Never call `_unsafeUnwrap` outside tests.

## Consider

### Use case owns the transaction

- Use when: a use case writes more than one row or table, or writes and publishes an event.
- A `UnitOfWork` port with `run(fn)`, where `fn` returns a `ResultAsync`. The adapter opens a Drizzle transaction, and repositories in the same awilix scope join it.
- An `Err` must roll back too, not only a throw. The adapter turns an `Err` into a rollback and returns the `Err`. See `references/layout.md`.
- Skip for a single-statement write.

### Events between modules

- Use when: a module must react to another module's change, and the caller should not know about it.
- Event schemas live in `packages/contracts`. Name them `<module>.<pastTenseVerb>`. Payloads carry IDs and changed values.
- Start in-process: an `EventBus` port whose adapter runs handlers after the transaction commits, each in its own awilix scope.
- Move delivery to pg-boss (published inside the transaction) when a lost or unretried event costs money, breaks data or a user would notice. Handlers must then be idempotent. Only the `eventBus` registration changes.
- Skip when a direct call through `index.ts` is enough.

### Background jobs

- Use when: work is slow, retried, scheduled, or must survive a restart.
- The queue is a per-project choice (`tech-stack`); pg-boss is the usual pick. Its payload schema lives in `packages/contracts`. The worker parses the payload, creates an awilix scope, resolves the use case and calls it.
- An `Err` the job cannot recover from completes the job and records the error. A throw fails the run, so the queue retries it.
- Each run is one unit of work with one root span (`o11y-standards`).

### Tests per layer

- Use when: the module has a domain or ports.

| Layer | Test |
|-------|------|
| Domain | Unit tests on the returned Results. No mocks. |
| Use case | In-memory fakes of its ports, registered with `asValue` in a test container. |
| Adapter | Integration test against real Postgres (PGlite or Testcontainers, per `tech-stack`). |
| Route | A few end-to-end tests through Hono. |

- If a use case is hard to test with fakes, the port is shaped wrong.
- Skip the fakes for a tiny flat module. Test it through its routes with a real database.
