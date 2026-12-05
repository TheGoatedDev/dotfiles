---
name: folder-structure
description: Use when creating a new project, app, package, backend module or frontend feature, or when deciding where a file goes. Defines the user's default folder layout for a Turborepo monorepo (apps/api modules, apps/web and apps/mobile features, shared packages including packages/db and packages/contracts), file naming and test placement. Also when the user says "folder structure", "project layout" or "where does this go".
---

# Folder structure

The default layout. Projects differ, so treat it as a starting point, not a rule. In an existing project, follow the layout it already has.

Libraries come from `tech-stack`. The monorepo tooling is in the `turborepo` and `pnpm` skills.

## Tree

```
apps/
  api/
    src/
      main.ts              # awilix container, starts the server
      app.ts               # Hono app, middleware, module routes
      worker.ts            # background job workers, when the project has jobs
      modules/<name>/      # one folder per business area (orders, billing)
        index.ts           # what other modules may import
      shared/              # infrastructure every module uses: db, http, auth
  web/
    src/
      routes/              # TanStack Router file routes, thin
      features/<name>/     # components and hooks for one feature
      components/ui/       # shadcn
      hooks/               # hooks used by more than one feature
      lib/                 # small helpers
    e2e/                   # Playwright
  mobile/
    app/                   # Expo Router routes, thin
    features/<name>/
    components/
    lib/
packages/
  db/
    src/schema/<module>.ts # one file per owning module, plus auth.ts
    src/schema/index.ts
    src/client.ts
    drizzle.config.ts
    drizzle/               # migrations
  contracts/
    src/<module>/          # request, response, event and job payload schemas
  api-client/              # Kubb output (api-standards)
  ui/  i18n/  telemetry/  config/
```

## Backend modules

- One folder per business area under `apps/api/src/modules/`. Feature names in `web` and `mobile` match.
- Start flat, with role suffixes: `orders.routes.ts`, `orders.repo.ts`, `orders.queries.ts`, `place-order.ts`.
- Split into `domain/`, `application/` and `infrastructure/` when the module has real business rules or grows past about eight files.
- `index.ts` exports what other modules may use. Other modules import only from it.
- `shared/` holds infrastructure that every module uses. Business code always belongs to a module.

## Frontend

- Route files stay thin: load data, render a feature component.
- A feature's components and hooks live in `features/<name>/`.
- A hook used by more than one feature goes in `src/hooks/`.
- Code moves into a package only when web and mobile both need it.

## Packages

- Create a package only when two or more apps share the code.
- Scope every package with the project name: `@<project>/db`, `@<project>/contracts`. They are not published.
- `packages/db` owns the Drizzle schema, the client and the migrations. The API, the worker and scripts import `@<project>/db`.
  - `db:generate` (`drizzle-kit generate`) and `db:migrate` (`drizzle-kit migrate`) are scripts in `packages/db`, run through Turbo.
  - The deploy runs `db:migrate` before the API starts.
- `packages/contracts` holds every Zod schema that crosses a process or module boundary, in one folder per backend module. It imports only `zod`. It never imports from `apps/*`.
- No package imports from `apps/*`.

## Files

- kebab-case for every file, including React components (`order-card.tsx`).
- Role suffixes where they help: `.routes.ts`, `.repo.ts`, `.queries.ts`, `.schema.ts`, `.test.ts`.
- Tests sit next to the code they test (`orders.repo.test.ts`). Playwright tests are in `apps/web/e2e/`.
- Import inside a package with `@/` (see `tech-stack`). Import other packages by name, never by relative path.
