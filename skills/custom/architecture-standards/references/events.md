# Events and the command bus

## Event types

Event names and payloads live in `shared-kernel/events.ts`, so a listener never imports the emitting module.

```ts
// shared-kernel/events.ts
export type Events = {
  'orders.placed': { orderId: string }
  'billing.invoice-paid': { invoiceId: string; orderId: string }
}
export type EventName = keyof Events
```

Name events `<module>.<past-tense-verb>`. Payloads carry IDs and the changed values, not whole entities.

## Port

```ts
export interface EventBus {
  publish<E extends EventName>(name: E, payload: Events[E]): Promise<void>
}
export type EventHandler<E extends EventName> = (payload: Events[E]) => Promise<void>
```

Handlers live in the listening module (`infrastructure/handlers.ts`), are registered in awilix as scoped factories, and call a use case of that module. A singleton `subscriptions` map in `main.ts` lists, per event, the registration names of its handlers:

```ts
const subscriptions: { [E in EventName]?: string[] } = {
  'orders.placed': ['billingOnOrderPlaced'],
}
```

## Adapter 1: in-memory (start here)

Buffers events and runs handlers after the transaction commits, so a rollback never sends an email.

```ts
type Deps = { dbSession: DbSession; subscriptions: typeof subscriptions; rootContainer: AwilixContainer }

export const makeInMemoryEventBus = ({ dbSession, subscriptions, rootContainer }: Deps): EventBus => ({
  async publish(name, payload) {
    dbSession.afterCommit(async () => {
      for (const handlerName of subscriptions[name] ?? []) {
        const scope = rootContainer.createScope()   // each handler is its own unit of work
        await scope.resolve<EventHandler<typeof name>>(handlerName)(payload)
      }
    })
  },
})
```

Register `rootContainer: asValue(container)` and `subscriptions: asValue(subscriptions)` in `main.ts`.

Limit: an event is lost if the process dies after commit and before the handlers finish, and a failing handler is not retried.

## Adapter 2: outbox (upgrade)

Switch when a lost or unretried event costs money, breaks data between modules, or a user would notice. Also switch when a handler is slow enough to hurt request latency.

- `publish` inserts a row into an `outbox` table through `dbSession.executor()`, inside the use case's transaction.
- A pg-boss worker reads the outbox (or the adapter sends straight to pg-boss through the same transaction, if the current pg-boss API supports that; check with `find-docs`) and runs each handler in its own scope.
- Delivery is at least once. Every handler must be idempotent: check by event ID, or make the write an upsert.

Only the awilix registration of `eventBus` changes. Use cases and handlers stay the same.

## Command bus (only on a trigger)

Default: routes and jobs resolve use cases directly. Add a bus only when one of these is true:

- Several use cases need the same wrapping (transaction, audit log, authorisation, retry) and repeating it in each one has become messy.
- The same command runs from several entry points (HTTP, queue, CLI) and each one rebuilds the same plumbing.

Hand-roll it. No library.

```ts
type Commands = {
  placeOrder: { input: { orderId: string }; output: void }
}

export const makeCommandBus = ({ scope }: { scope: AwilixContainer }) =>
  async <C extends keyof Commands>(name: C, input: Commands[C]['input']): Promise<Commands[C]['output']> => {
    const handler = scope.resolve<(i: Commands[C]['input']) => Promise<Commands[C]['output']>>(name)
    return withAudit(name, () => handler(input))   // the shared wrapping is why the bus exists
  }
```

Do not add a query bus. Query functions stay direct calls.
