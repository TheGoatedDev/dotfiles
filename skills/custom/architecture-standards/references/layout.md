# Layout and code

Examples use an `orders` module at tier 2. A tier 1 module drops `domain/`.

## Tree

```
src/
  main.ts                      # root container, registers modules, starts Hono / workers
  shared-kernel/
    errors.ts                  # DomainError
    events.ts                  # event type map shared by modules
    unit-of-work.ts            # UnitOfWork port
  modules/
    orders/
      index.ts                 # public API: registerOrders, public query fns, types
      domain/
        order.ts               # entity + rules
        order-errors.ts
      application/
        ports.ts               # OrderRepository, ...
        place-order.ts         # use case
        list-orders.ts         # query fn signature + DTO
      infrastructure/
        schema.ts              # pgSchema('orders') tables
        drizzle-order-repository.ts
        list-orders.query.ts   # query fn implementation
        routes.ts              # Hono routes
        register.ts            # awilix registrations
    billing/
      ...
  infrastructure/
    db.ts                      # pool, DbSession (unit of work adapter)
```

## Domain

```ts
// modules/orders/domain/order.ts
import { DomainError } from '#shared-kernel/errors'

export type Order = { id: string; status: 'draft' | 'placed'; lines: Line[] }

export function placeOrder(order: Order): Order {
  if (order.lines.length === 0) throw new DomainError('order_empty', 422, 'Order has no lines')
  if (order.status !== 'draft') throw new DomainError('order_not_draft', 409, 'Order already placed')
  return { ...order, status: 'placed' }
}
```

## Port

```ts
// modules/orders/application/ports.ts
export interface OrderRepository {
  findById(id: string): Promise<Order | undefined>
  save(order: Order): Promise<void>
}
```

```ts
// shared-kernel/unit-of-work.ts
export interface UnitOfWork {
  run<T>(fn: () => Promise<T>): Promise<T>
}
```

## Use case (write)

```ts
// modules/orders/application/place-order.ts
type Deps = { orderRepository: OrderRepository; unitOfWork: UnitOfWork; eventBus: EventBus }

export const makePlaceOrder = ({ orderRepository, unitOfWork, eventBus }: Deps) =>
  async (orderId: string) =>
    unitOfWork.run(async () => {
      const order = await orderRepository.findById(orderId)
      if (!order) throw new DomainError('order_not_found', 404, 'Order not found')
      const placed = placeOrder(order)
      await orderRepository.save(placed)
      await eventBus.publish('orders.placed', { orderId })
    })

export type PlaceOrder = ReturnType<typeof makePlaceOrder>
```

## Query function (read)

```ts
// modules/orders/application/list-orders.ts
export type OrderSummary = { id: string; status: string; total: number }
export type ListOrders = (customerId: string) => Promise<OrderSummary[]>

// modules/orders/infrastructure/list-orders.query.ts
export const makeListOrders = ({ db }: { db: Db }): ListOrders =>
  (customerId) => db.select({ ... }).from(orders).where(eq(orders.customerId, customerId))
```

Queries use the root `db` (singleton). They do not need the unit of work.

## Unit of work adapter

Repositories and the outbox read the current executor from the scoped `dbSession`, so they join the transaction that the use case opened.

```ts
// infrastructure/db.ts
export const makeDbSession = ({ db }: { db: Db }) => {
  let current: Db | Tx = db
  const afterCommit: Array<() => Promise<void>> = []
  return {
    executor: () => current,
    afterCommit: (fn: () => Promise<void>) => afterCommit.push(fn),
    async run<T>(fn: () => Promise<T>): Promise<T> {
      const result = await db.transaction(async (tx) => {
        current = tx
        try { return await fn() } finally { current = db }
      })
      for (const hook of afterCommit.splice(0)) await hook()
      return result
    },
  }
}
```

```ts
// modules/orders/infrastructure/drizzle-order-repository.ts
export const makeDrizzleOrderRepository = ({ dbSession }: { dbSession: DbSession }): OrderRepository => ({
  findById: (id) => dbSession.executor().query.orders.findFirst({ where: eq(orders.id, id) }),
  save: async (order) => { await dbSession.executor().insert(orders).values(order).onConflictDoUpdate(...) },
})
```

## Wiring (awilix)

```ts
// modules/orders/infrastructure/register.ts
export function registerOrders(container: AwilixContainer) {
  container.register({
    orderRepository: asFunction(makeDrizzleOrderRepository).scoped(),
    placeOrder: asFunction(makePlaceOrder).scoped(),
    listOrders: asFunction(makeListOrders).singleton(),
  })
}
```

```ts
// main.ts
const container = createContainer({ injectionMode: 'PROXY', strict: true })
container.register({
  db: asValue(db),
  dbSession: asFunction(makeDbSession).scoped(),
  unitOfWork: aliasTo('dbSession'),
  eventBus: asFunction(makeInMemoryEventBus).scoped(),
})
registerOrders(container)
registerBilling(container)

app.use(async (c, next) => {
  c.set('scope', container.createScope())
  await next()
})
```

```ts
// modules/orders/infrastructure/routes.ts
app.openapi(placeOrderRoute, async (c) => {
  const placeOrder = c.var.scope.resolve<PlaceOrder>('placeOrder')
  await placeOrder(c.req.valid('param').id)
  return c.body(null, 204)
})
```

Job handlers do the same: `const scope = container.createScope()` per job, then resolve the use case.

`strict: true` rejects a singleton that depends on something scoped. If you hit that error, the dependency belongs in the scope.

## Cross-module call

```ts
// modules/billing/index.ts
export { registerBilling } from './infrastructure/register'
export type { GetInvoiceSummary, InvoiceSummary } from './application/get-invoice-summary'
```

```ts
// modules/orders/application/place-order.ts
import type { GetInvoiceSummary } from '#modules/billing'   // index.ts only

type Deps = { getInvoiceSummary: GetInvoiceSummary; ... }
```

## Use case test

```ts
const scope = createContainer({ injectionMode: 'PROXY', strict: true })
scope.register({
  orderRepository: asValue(inMemoryOrderRepository([draftOrder])),
  unitOfWork: asValue({ run: (fn) => fn() }),
  eventBus: asValue(recordingEventBus()),
  placeOrder: asFunction(makePlaceOrder),
})
await scope.cradle.placeOrder(draftOrder.id)
```

## Boundary rules (tier 2: dependency-cruiser in CI)

```js
// .dependency-cruiser.cjs (forbidden)
[
  {
    name: 'no-cross-module-internals',
    from: { path: '^src/modules/([^/]+)/' },
    to: { path: '^src/modules/([^/]+)/(?!index\\.ts$)', pathNot: '^src/modules/$1/' },
  },
  {
    name: 'domain-is-pure',
    from: { path: '^src/modules/[^/]+/domain/' },
    to: { pathNot: ['^src/modules/[^/]+/domain/', '^src/shared-kernel/'] },
  },
  {
    name: 'application-not-infrastructure',
    from: { path: '^src/modules/[^/]+/application/' },
    to: { path: '/infrastructure/' },
  },
]
```

Check rule syntax against current dependency-cruiser docs (`find-docs`) before you add it.
