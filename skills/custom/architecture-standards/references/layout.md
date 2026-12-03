# Layout and sketches

The code below is a sketch of the shape. Check every import and signature against the installed Effect version before you write it (`node_modules/effect/AGENTS.md`, `ai-docs/`, `effect-ts` skill). The HTTP, SQL and OpenTelemetry modules are `@stability unstable`.

## Tree

```
apps/
  api/src/
    main.ts                        # merges Layers, Layer.launch
    shared-kernel/
      ids.ts                       # ID brands
      errors.ts                    # base error
    modules/
      orders/                      # layered module
        index.ts                   # public: OrdersLayer, use cases, query fns
        domain/
          order.ts                 # Schema.Class + rules
          errors.ts                # Schema.TaggedError
        application/
          ports.ts                 # Context.Service ports
          place-order.ts           # Effect.fn use case
          list-orders.ts           # query fn signature
        infrastructure/
          schema.ts                # Drizzle tables
          order-repository.ts      # port Layer
          list-orders.query.ts     # query fn implementation
          http.ts                  # HttpApiBuilder.group handlers
          jobs.ts                  # pg-boss handlers
      tags/                        # tiny module, flat
        index.ts
        tags.http.ts
        tags.query.ts
  web/                             # SPA, imports packages/contracts
packages/
  contracts/src/
    api.ts                         # HttpApi.make(...).add(groups)
    orders/
      http.ts                      # HttpApiGroup + endpoints
      dto.ts                       # request / response schemas
      problems.ts                  # HttpApiError.Problem errors
      events.ts                    # event schemas
      jobs.ts                      # job payload schemas
```

## Contract

```ts
// packages/contracts/src/orders/problems.ts
export class OrderNotFoundProblem extends HttpApiError.Problem<OrderNotFoundProblem>()('OrderNotFoundProblem', {
  type: 'about:blank',
  status: 404,
  title: 'Order not found',
}, { code: Schema.Literal('order_not_found') }) {}

// packages/contracts/src/orders/http.ts
export class OrdersGroup extends HttpApiGroup.make('orders')
  .add(
    HttpApiEndpoint.post('placeOrder', '/v1/orders/:id/place', {
      params: { id: OrderId },
      success: OrderDto,
      error: [OrderNotFoundProblem, OrderNotDraftProblem, OrderEmptyProblem],
    }),
  ) {}
```

## Domain

```ts
// apps/api/src/modules/orders/domain/order.ts
export class Order extends Schema.Class<Order>('Order')({
  id: OrderId,
  status: Schema.Literals(['draft', 'placed']),
  lines: Schema.Array(Line),
}) {}

export class OrderNotFound extends Schema.TaggedError<OrderNotFound>()('OrderNotFound', {}) {}
export class OrderEmpty extends Schema.TaggedError<OrderEmpty>()('OrderEmpty', {}) {}
export class OrderNotDraft extends Schema.TaggedError<OrderNotDraft>()('OrderNotDraft', {}) {}

export const place = Effect.fnUntraced(function* (order: Order) {
  if (order.lines.length === 0) return yield* new OrderEmpty()
  if (order.status !== 'draft') return yield* new OrderNotDraft()
  return new Order({ ...order, status: 'placed' })
})
```

## Port and adapter

```ts
// application/ports.ts
export class OrderRepository extends Context.Service<OrderRepository, {
  findById(id: OrderId): Effect.Effect<Option.Option<Order>>
  save(order: Order): Effect.Effect<void>
}>()('api/orders/OrderRepository') {}

// infrastructure/order-repository.ts
export const OrderRepositoryLive = Layer.effect(
  OrderRepository,
  Effect.gen(function* () {
    const db = yield* Db // Drizzle Effect driver; see the Drizzle docs for setup
    return OrderRepository.of({
      findById: Effect.fn('OrderRepository.findById')(function* (id) { /* db.select ... */ }),
      save: Effect.fn('OrderRepository.save')(function* (order) { /* db.insert ... onConflictDoUpdate */ }),
    })
  }),
)
```

Database failures are defects inside the adapter (`Effect.orDie`) unless a caller can act on them.

## Use case

```ts
// application/place-order.ts
export const placeOrder = Effect.fn('placeOrder')(function* (id: OrderId) {
  const repo = yield* OrderRepository
  const order = yield* repo.findById(id).pipe(
    Effect.flatMap(Option.match({ onNone: () => new OrderNotFound(), onSome: Effect.succeed })),
  )
  const placed = yield* place(order)
  yield* repo.save(placed)
  return placed
})
```

Domain errors (`OrderNotFound`, `OrderEmpty`) stay separate from the contract's problems (`OrderNotFoundProblem`). The handler maps one to the other, so the wire format can change without touching the domain.

## Query function

```ts
// infrastructure/list-orders.query.ts
export const listOrders = Effect.fn('listOrders')(function* (customerId: CustomerId) {
  const db = yield* Db
  return yield* db.select({ /* DTO fields */ }).from(orders).where(eq(orders.customerId, customerId))
})
```

It returns the DTO shape from `packages/contracts`. No repository, no entity.

## Handler

```ts
// infrastructure/http.ts
export const OrdersHttp = HttpApiBuilder.group(Api, 'orders', Effect.fn(function* (handlers) {
  return handlers.handleAll({
    placeOrder: ({ params }) =>
      placeOrder(params.id).pipe(
        Effect.map(toOrderDto),
        Effect.catchTags({
          OrderNotFound: () => Effect.fail(new OrderNotFoundProblem({ code: 'order_not_found' })),
          OrderNotDraft: () => Effect.fail(new OrderNotDraftProblem({ code: 'order_not_draft' })),
          OrderEmpty: () => Effect.fail(new OrderEmptyProblem({ code: 'order_empty' })),
        }),
      ),
  })
}))
```

## Module index and wiring

```ts
// modules/orders/index.ts
export const OrdersLayer = Layer.mergeAll(OrderRepositoryLive /*, other adapters */)
export { OrdersHttp } from './infrastructure/http'
export { listOrders } from './infrastructure/list-orders.query'

// main.ts
const ApiRoutes = HttpApiBuilder.layer(Api, { openapiPath: '/openapi.json' }).pipe(
  Layer.provide([OrdersHttp, TagsHttp]),
  Layer.provide([OrdersLayer, TagsLayer]),
  Layer.provide(DbLive),
)

const Server = HttpRouter.serve(Layer.mergeAll(ApiRoutes, HttpApiScalar.layer(Api, { path: '/docs' }))).pipe(
  Layer.provide(NodeHttpServer.layer(createServer, { port })),
  Layer.provide(OtelTracer.layerGlobal),
)

Layer.launch(Server).pipe(NodeRuntime.runMain)
```

## Use case test

```ts
const OrderRepositoryTest = Layer.effect(OrderRepository, Effect.gen(function* () {
  const store = yield* Ref.make(new Map<OrderId, Order>([[draft.id, draft]]))
  return OrderRepository.of({
    findById: (id) => Ref.get(store).pipe(Effect.map((m) => Option.fromNullishOr(m.get(id)))),
    save: (o) => Ref.update(store, (m) => new Map(m).set(o.id, o)),
  })
}))

layer(OrderRepositoryTest)('placeOrder', (it) => {
  it.effect('places a draft order', () => Effect.gen(function* () {
    const placed = yield* placeOrder(draft.id)
    assert.strictEqual(placed.status, 'placed')
  }))
})
```

## Job worker

```ts
// main or worker entry: one runtime, same Layers as the API
const runtime = ManagedRuntime.make(Layer.mergeAll(OrdersLayer).pipe(Layer.provide(DbLive), Layer.provide(OtelTracer.layerGlobal)))

await boss.work('orders.send-confirmation', async ([job]) => {
  await runtime.runPromise(
    Schema.decodeUnknownEffect(SendConfirmationJob)(job.data).pipe(
      Effect.flatMap(sendConfirmation),
      (effect) => withEvent('job orders.send-confirmation', {}, effect), // o11y-standards
    ),
  )
})
```

A failed run rejects, so pg-boss retries it.
