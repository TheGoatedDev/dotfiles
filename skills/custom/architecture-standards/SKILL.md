---
name: architecture-standards
description: Use when starting a backend app, adding a backend module, use case, port, adapter, contract, event or job, making one module call another, or reviewing backend structure. Defines the user's backend architecture on Effect 4 as a menu of patterns (modules with layers, packages/contracts, ports as Effect services, Layers for DI, typed errors, reads that skip the domain, dependency-cruiser), loosely based on Herberto Graça's Explicit Architecture. Also when the user says "architecture", "hexagonal", "ports and adapters", "clean architecture" or "DDD".
---

# Architecture standards

Backend architecture on Effect 4. Loosely based on [Explicit Architecture](https://herbertograca.com/2017/11/16/explicit-architecture-01-ddd-hexagonal-onion-clean-cqrs-how-i-put-it-all-together/).

This is a menu, not a rulebook. Each pattern says when to use it and when to skip it.

- **Prefer:** the default. Follow it unless the "skip when" applies or the project already does something else.
- **Consider:** reach for it when its "use when" applies. Otherwise leave it out.

In an existing project, follow its conventions. Bring in these patterns only for new modules or a module that is being rewritten anyway.

Libraries come from `tech-stack`. Endpoint conventions come from `api-standards`. Telemetry comes from `o11y-standards`. Load the `effect-ts` skill for Effect APIs, and check every Effect call against the installed package (`node_modules/effect/AGENTS.md`, `ai-docs/`).

Load a reference when the task needs it:

- [references/layout.md](references/layout.md): folder tree and a sketch of each piece (contract, domain, port, adapter, use case, query, handler, wiring, test, job).
- [references/boundaries.md](references/boundaries.md): dependency-cruiser rules.

## Prefer

### Modules, then layers

- Use when: always, for backend code in `apps/api`.
- Package by bounded context first: `apps/api/src/modules/<context>/`. Inside, split by layer: `domain/`, `application/`, `infrastructure/`.
- Skip the layer folders for a tiny module (a few CRUD endpoints, no rules). Keep its files flat. Split into layers when it gains real rules.
- `apps/api/src/shared-kernel/` holds only ID brands and the base error. Keep it small.

### Dependencies point inward

- Use when: always, in a layered module.
- `infrastructure` imports `application` and `domain`. `application` imports `domain` and ports. `domain` imports only `domain`, `shared-kernel` and `effect`.
- dependency-cruiser enforces this in CI. See `references/boundaries.md`.

### Contracts in `packages/contracts`

- Use when: a schema crosses a process or module boundary.
- `packages/contracts` holds every such schema: the `HttpApi` groups and endpoints, request and response DTOs, error problems, domain event schemas between modules, job payloads, outbound webhook payloads, WebSocket and SSE messages.
- It imports only `effect`. It never imports from `apps/*`.
- The SPA, mobile app and API import what they need from it. The SPA imports by deep path to keep its bundle small.
- Skip for types that stay inside one module.

### Ports as Effect services

- Use when: the dependency is I/O and a test wants a fake, or you may swap the implementation (database, mail, storage, queue, external API).
- Define the port as a `Context.Service` in `application/`. Shape it to what the use case needs (`orders.findById(id)`), not to the tool's API.
- Put the implementation Layer in `infrastructure/`.
- Skip for pure libraries, and for I/O no test will fake. Use those directly from the adapter.
- No port on the driving side. Handlers and job workers call use cases directly.

### Layers for wiring

- Use when: always. Effect Layers are the DI container. Do not add another one.
- Each port implementation is a Layer. Each module's `index.ts` exports one Layer that provides its adapters.
- `apps/api/src/main.ts` merges the module Layers with infrastructure (database, OpenTelemetry, HTTP server) and runs them with `Layer.launch`.
- Tests provide fake Layers in place of the real ones.

### Domain built from Effect data

- Use when: a module has rules, invariants or state transitions.
- Entities and value objects are `Schema.Class`. Domain errors are `Schema.TaggedError`.
- Rules are pure functions. A rule that can fail returns `Effect<A, DomainError>` with no requirements. It never needs a service.
- Skip the domain layer for a CRUD module with no rules.

### Use cases as `Effect.fn`

- Use when: a write, or anything with a rule.
- One `Effect.fn("placeOrder")` per use case in `application/`. It reads ports from context, calls domain rules, saves through ports.
- Its requirements type lists the ports it uses, so a missing Layer is a type error.

### Reads skip the domain

- Use when: a read only returns data.
- A query function runs SQL and returns the DTO from `packages/contracts`. No repository, no entity.
- Skip when the read must apply a domain rule (a computed status, a permission check). Then go through the domain.

### Modules talk through `index.ts`

- Use when: one module needs another module's data or action.
- Import only from the other module's `index.ts`. It exports the module Layer, public query functions and use cases, nothing else.
- For side effects in another module, consider events (below).

### Each module writes its own tables

- Use when: always.
- A module writes only to its own tables. It may read other modules' tables, but prefer their public query functions.
- One Postgres schema is fine. Move to a schema per module only when a module becomes its own service.

### Errors in the error channel

- Use when: always.
- Domain and use case failures are tagged errors in the `E` channel. No exceptions for expected failures.
- The HTTP handler maps them to the contract's `HttpApiError.Problem` errors (problem+json per `api-standards`).
- Unexpected failures become defects (`Effect.orDie`) and render as `500`.

## Consider

### Use case owns the transaction

- Use when: a use case writes more than one row or table, or writes and publishes an event.
- A `UnitOfWork` port with `run(effect)`. The adapter wraps the effect in the database transaction (the Drizzle Effect driver uses `SqlClient.withTransaction`, which is fiber-scoped, so repositories on the same client join it). The fake runs the effect as-is.
- Verify once per project with an integration test that a failure rolls back every write.
- Skip for a single-statement write.

### Events between modules

- Use when: a module must react to another module's change, and the caller should not know about it.
- Event schemas live in `packages/contracts`. Name them `<module>.<pastTenseVerb>`. Payloads carry IDs and changed values.
- Start in-process: an `EventBus` port backed by Effect `PubSub`, publishing after the transaction commits.
- Move delivery to pg-boss (published inside the transaction) when a lost or unretried event costs money, breaks data or a user would notice. Handlers must then be idempotent.
- Skip when a direct call through `index.ts` is enough.

### Background jobs

- Use when: work is slow, retried, scheduled, or must survive a restart.
- pg-boss queues the job. Its payload schema lives in `packages/contracts`. The worker decodes it and runs a use case through a `ManagedRuntime` built from the same Layers as the API.
- Each run is one unit of work with one root span (`o11y-standards`).

### Tests per layer

- Use when: the module has a domain or ports.

| Layer | Test |
|-------|------|
| Domain | `it.effect` unit tests. No Layers. |
| Use case | `it.effect` with fake Layers (`Ref`-backed) for its ports. |
| Adapter | Integration test against real Postgres. |
| HTTP | `HttpApiTest`, through the typed client, no server. |

- If a use case is hard to test with fakes, the port is shaped wrong.
- Skip the fakes for a tiny flat module. Test it through `HttpApiTest` with a real database.
