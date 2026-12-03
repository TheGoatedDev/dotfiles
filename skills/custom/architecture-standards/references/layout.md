# Layout and sketches

The code below is a sketch of the shape. Check awilix, neverthrow, Drizzle and `@hono/zod-openapi` signatures with `find-docs` before you write it.

## Tree

```
apps/
  api/src/
    main.ts                        # root container, registers modules, Hono app, workers
    shared-kernel/
      ids.ts                       # ID types
      errors.ts                    # base error type
      unit-of-work.ts              # UnitOfWork interface
    infrastructure/
      db.ts                        # pool, DbSession (unit of work adapter)
    modules/
      orders/                      # layered module
        index.ts                   # public: registerOrders, use case types, query fns
        domain/
          order.ts                 # types + rules returning Result
          errors.ts                # error union
        application/
          ports.ts                 # port interfaces
          place-order.ts           # use case factory
        infrastructure/
          schema.ts                # Drizzle tables
          drizzle-order-repository.ts
          list-orders.query.ts     # query fn
          routes.ts                # app.openapi handlers
          problems.ts              # toProblem map
          register.ts              # awilix registrations
      tags/                        # tiny module, flat
        index.ts
        tags.routes.ts
        tags.query.ts
  web/                             # SPA: Kubb client + contracts schemas
packages/
  contracts/src/
    orders/
      routes.ts                    # createRoute definitions
      schemas.ts                   # request / response Zod schemas
      problems.ts                  # problem codes
      events.ts                    # event schemas
      jobs.ts                      # job payload schemas
```

## Contract

```ts
// packages/contracts/src/orders/routes.ts
export const placeOrderRoute = createRoute({
  method: 'post',
  path: '/v1/orders/{id}/place',
  operationId: 'placeOrder',
  summary: 'Place a draft order',
  tags: ['orders'],
  request: { params: z.object({ id: OrderId }) },
  responses: {
    200: { content: { 'application/json': { schema: OrderResponse } }, description: 'Placed' },
    404: problemResponse('order_not_found'),
    409: problemResponse('order_not_draft'),
    422: problemResponse('order_empty'),
  },
})
```

## Domain

```ts
// modules/orders/domain/errors.ts
export type OrderError =
  | { type: 'order_not_found' }
  | { type: 'order_empty' }
  | { type: 'order_not_draft' }

// modules/orders/domain/order.ts
export type Order = { id: OrderId; status: 'draft' | 'placed'; lines: Line[] }

export function place(order: Order): Result<Order, OrderError> {
  if (order.lines.length === 0) return err({ type: 'order_empty' })
  if (order.status !== 'draft') return err({ type: 'order_not_draft' })
  return ok({ ...order, status: 'placed' })
}
```

## Port and adapter

```ts
// application/ports.ts
export interface OrderRepository {
  findById(id: OrderId): Promise<Order | undefined>
  save(order: Order): Promise<void>
}

// infrastructure/drizzle-order-repository.ts
export const makeDrizzleOrderRepository = ({ dbSession }: { dbSession: DbSession }): OrderRepository => ({
  findById: (id) => dbSession.executor().query.orders.findFirst({ where: eq(orders.id, id) }),
  save: async (order) => { await dbSession.executor().insert(orders).values(order).onConflictDoUpdate(/* ... */) },
})
```

Adapters throw on infrastructure failure. The use case does not see it; `onError` returns `500`.

## Use case

```ts
// application/place-order.ts
type Deps = { orderRepository: OrderRepository; unitOfWork: UnitOfWork }

export const makePlaceOrder = ({ orderRepository, unitOfWork }: Deps) =>
  (id: OrderId): ResultAsync<Order, OrderError> =>
    unitOfWork.run(() =>
      safeTry(async function* () {
        const found = await orderRepository.findById(id)
        if (!found) return err({ type: 'order_not_found' } as const)
        const placed = yield* place(found)
        await orderRepository.save(placed)
        return ok(placed)
      }),
    )

export type PlaceOrder = ReturnType<typeof makePlaceOrder>
```

## Query function

```ts
// infrastructure/list-orders.query.ts
export const makeListOrders = ({ db }: { db: Db }) =>
  (customerId: CustomerId): Promise<z.infer<typeof OrderListResponse>> =>
    db.select({ /* response fields */ }).from(orders).where(eq(orders.customerId, customerId)).then(toPage)
```

It returns the response shape from `packages/contracts`. It uses the root `db`, not the unit of work.

## Route

```ts
// infrastructure/problems.ts
const problems: Record<OrderError['type'], { status: 404 | 409 | 422; title: string }> = {
  order_not_found: { status: 404, title: 'Order not found' },
  order_not_draft: { status: 409, title: 'Order already placed' },
  order_empty: { status: 422, title: 'Order has no lines' },
}
export const toProblem = (e: OrderError) => ({ type: 'about:blank', code: e.type, ...problems[e.type] })

// infrastructure/routes.ts
app.openapi(placeOrderRoute, async (c) => {
  const placeOrder = c.var.scope.resolve<PlaceOrder>('placeOrder')
  return (await placeOrder(c.req.valid('param').id)).match(
    (order) => c.json(toOrderResponse(order), 200),
    (error) => problemJson(c, toProblem(error)), // sets status, content-type, instance
  )
})
```

The `Record` keyed by the error union makes a new error a type error until it has a status.

## Unit of work

Repositories read the current executor from the scoped `DbSession`, so they join the transaction that the use case opened. An `Err` rolls back as well as a throw.

```ts
// apps/api/src/shared-kernel/unit-of-work.ts
export interface UnitOfWork {
  run<T, E>(fn: () => ResultAsync<T, E>): ResultAsync<T, E>
}

// apps/api/src/infrastructure/db.ts
class Rollback<E> { constructor(readonly error: E) {} }

export const makeDbSession = ({ db }: { db: Db }) => {
  let current: Db | Tx = db
  const afterCommit: Array<() => Promise<void>> = []
  return {
    executor: () => current,
    afterCommit: (fn: () => Promise<void>) => void afterCommit.push(fn),
    run<T, E>(fn: () => ResultAsync<T, E>): ResultAsync<T, E> {
      const attempt = async (): Promise<Result<T, E>> => {
        try {
          const value = await db.transaction(async (tx) => {
            current = tx
            try {
              const result = await fn()
              if (result.isErr()) throw new Rollback(result.error)
              return result.value
            } finally {
              current = db
            }
          })
          for (const hook of afterCommit.splice(0)) await hook()
          return ok(value)
        } catch (e) {
          if (e instanceof Rollback) return err(e.error as E)
          throw e
        }
      }
      return new ResultAsync(attempt())
    },
  }
}
```

One `run` per use case. No nesting, and no two `run`s in parallel in one scope.

## Wiring

```ts
// modules/orders/infrastructure/register.ts
export function registerOrders(container: AwilixContainer) {
  container.register({
    orderRepository: asFunction(makeDrizzleOrderRepository).scoped(),
    placeOrder: asFunction(makePlaceOrder).scoped(),
    listOrders: asFunction(makeListOrders).singleton(),
  })
}

// main.ts
const container = createContainer({ injectionMode: 'PROXY', strict: true })
container.register({
  db: asValue(db),
  dbSession: asFunction(makeDbSession).scoped(),
  unitOfWork: aliasTo('dbSession'),
})
registerOrders(container)
registerTags(container)

app.use(async (c, next) => {
  c.set('scope', container.createScope())
  await next()
})
```

## Use case test

```ts
const container = createContainer({ injectionMode: 'PROXY', strict: true })
container.register({
  orderRepository: asValue(inMemoryOrderRepository([draftOrder])),
  unitOfWork: asValue({ run: (fn) => fn() }),
  placeOrder: asFunction(makePlaceOrder),
})

const result = await container.cradle.placeOrder(draftOrder.id)
expect(result._unsafeUnwrap().status).toBe('placed')

const empty = await container.cradle.placeOrder(emptyOrder.id)
expect(empty._unsafeUnwrapErr()).toEqual({ type: 'order_empty' })
```

## Job worker

```ts
await boss.work('orders.send-confirmation', async ([job]) => {
  const payload = SendConfirmationJob.parse(job.data)        // packages/contracts
  const scope = container.createScope()
  const result = await withEvent('job orders.send-confirmation', {}, () =>   // o11y-standards
    scope.resolve<SendConfirmation>('sendConfirmation')(payload),
  )
  if (result.isErr()) recordJobError(result.error)            // expected failure: do not retry
})
```

A throw fails the run, so pg-boss retries it.
