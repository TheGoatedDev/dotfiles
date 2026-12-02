---
name: architecture-standards
description: Use when starting a backend app, adding a backend module, use case, port or adapter, making one module call another, adding domain events or background jobs, or reviewing backend structure. Defines the user's backend architecture (modules by bounded context, application + domain layers, ports at I/O, CQRS-lite, awilix scopes, event bus with outbox upgrade), loosely based on Herberto Graça's Explicit Architecture. Also when the user says "architecture", "hexagonal", "ports and adapters", "clean architecture" or "DDD".
---

# Architecture standards

Backend only (Hono API, jobs, workers). Loosely based on [Explicit Architecture](https://herbertograca.com/2017/11/16/explicit-architecture-01-ddd-hexagonal-onion-clean-cqrs-how-i-put-it-all-together/).

These are guidelines, scaled to the module. Apply the lowest tier that fits. In an existing project, follow its conventions, even when they differ. Use this structure there only for a module that is being rewritten anyway.

Libraries come from `tech-stack`. Routes follow `api-standards`. Each request or job is one unit of work with one root span (`o11y-standards`). Look up current docs with `find-docs` before you write awilix, Drizzle or pg-boss code.

Load a reference when the task needs it:

- [references/layout.md](references/layout.md): folder tree, code for each layer, awilix wiring, dependency-cruiser rules.
- [references/events.md](references/events.md): event bus port, in-memory and outbox adapters, when to add a command bus.

## Tiers (per module, not per app)

| Tier | When | What |
|------|------|------|
| 0 | Script, prototype, spike | No rules. |
| 1 | CRUD: data in, data out, few rules | Module folder, repository port, query functions, use cases. No `domain/` layer. |
| 2 | Invariants across fields or entities, a state machine, money, or more than one entry point (HTTP, queue, CLI) | Tier 1 plus a pure `domain/` layer, domain events, and dependency-cruiser in CI. |

Move a module up when one of the tier 2 signals appears. Do not build tier 2 in advance.

## Modules

- Package by bounded context first, then by layer: `src/modules/<context>/{domain,application,infrastructure}`.
- `src/shared-kernel/` holds only what modules must share: event types, ID types, base error class. Keep it small.
- A module's public API is its `index.ts`: public query functions, use case types, event types it emits, its awilix registration. Nothing else is importable from outside.
- Synchronous need from another module: call its public API. Side effect in another module: publish an event and let that module listen.

## Layers

- `domain/`: entities, value objects, domain functions (rules spanning entities). Plain TypeScript. Imports nothing outside `domain/` and `shared-kernel/`. No Drizzle, Hono, Zod or awilix.
- `application/`: use cases, query function signatures, and port interfaces. Depends on `domain/` and ports only.
- `infrastructure/`: adapters that implement ports (Drizzle repositories, mailer, outbox), Hono routes, job handlers, the module's awilix registration.
- Dependencies point inward: infrastructure → application → domain.

## Ports

- Driven ports only, and only at real I/O: database, mail, queues, file storage, external APIs, the clock when tests need it.
- Shape each port to what the use case needs, not to the tool's API. `orders.findById(id)`, not `db.select()`.
- Driving side has no port. Hono routes and job handlers resolve the use case and call it.
- Use Zod, OpenTelemetry, `date-fns` and similar libraries directly. They are not I/O.

## Reads and writes (CQRS-lite)

- Write: route → use case → repository loads entity → domain logic → repository saves, inside a unit of work.
- Read: route → query function → SQL → DTO. Queries skip repositories and the domain model.
- No command bus by default. Add one only on the triggers in `references/events.md`.

## Data ownership

- One Postgres schema per module (Drizzle `pgSchema('<context>')`). A module writes only its own tables.
- Other modules read through the owner's public query functions, never its tables.
- Escape hatch for a cross-module join that must stay in SQL: a view owned by the module that exposes the data, published like a query function.

## Transactions

- The use case owns the transaction through a `UnitOfWork` port: `await unitOfWork.run(async () => { ... })`.
- Repositories and the outbox adapter resolved in the same scope join that transaction automatically.
- One `run` per use case. No nesting.

## Wiring

- awilix, `injectionMode: 'PROXY'`, `strict: true`.
- Root container: singletons only (DB pool, config, mailer client, event handlers registry).
- `container.createScope()` per HTTP request and per job. Scoped: unit of work, repositories, event bus, use cases.
- Each module exports `register<Context>(container)` from `index.ts`. `src/main.ts` calls them all.
- Factories (`asFunction(makePlaceOrder).scoped()`), not classes.

## Errors

- Domain and use case code throw typed errors that extend `DomainError` from `shared-kernel/` (`code`, `status`).
- The Hono `onError` handler maps them to problem+json (`api-standards`). Unknown errors become 500.
- No `Result` types.

## Tests

| Layer | Test |
|-------|------|
| Domain | Pure unit tests, no mocks. |
| Use case | In-memory fakes of the ports, registered in a test container. |
| Adapter | Integration tests against real Postgres (PGlite, or Testcontainers when you need extensions, per `tech-stack`). |
| Route | A few end-to-end tests through Hono. |

Fakes are the payoff for having ports. If a use case is hard to test with fakes, the port is shaped wrong.
