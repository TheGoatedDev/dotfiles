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
    src/schema/<module>.ts # one file per owning module
    src/schema/index.ts
    src/client.ts
    drizzle.config.ts
    drizzle/               # migrations (TS main; see Packages for other owners)
    schema.sql             # pg_dump of the migrated schema, read by other languages
  contracts/
    src/<module>/          # Zod: request, response, event and job payload schemas
    gen/schema/            # JSON Schema exported from Zod
    gen/go/  gen/rust/  gen/python/  # payload types per language, when the repo has them
  api-client/              # Kubb output (api-standards), src/<service>/ per API spec
  specs/                   # Quint specs of risky flows, traces/ generated (formal-verification)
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
- `packages/specs` holds Quint specs, one `<flow>.qnt` per flow, when the project has any. It is the exception to the rule above: a spec has consumers in several languages. Its `traces` task writes `traces/` (gitignored); each consumer depends on `@<project>/specs` and runs `dependsOn: ["^traces"]` before `test`. Layout, scripts and replay tests are in `formal-verification`.
- Scope every package with the project name: `@<project>/db`, `@<project>/contracts`. They are not published.
- `packages/db` holds the migrations, in the main backend's language. Only that language migrates.
  - TS main: the Drizzle schema, the client and `drizzle/`. The API, the worker and scripts import `@<project>/db`.
  - Python main: a uv workspace member with the SQLAlchemy models, `alembic.ini` and `migrations/`.
  - Go main: a Go module in `go.work` with goose `migrations/*.sql` and an `embed.go`.
  - Rust main: `migrations/` for `sqlx migrate`.
  - `db:generate` and `db:migrate` are scripts in `packages/db`, run through Turbo, whatever the tool. The deploy runs `db:migrate` before the API starts.
  - `packages/db/schema.sql` is the handoff to every other language: after `db:migrate`, `pg_dump --schema-only --no-owner --no-privileges` writes it. Commit it. CI fails on a diff.
  - A TS app that reads a database it does not own uses `drizzle-kit pull` for its schema. Do not keep `pull`'s generated migration.
- `packages/contracts` holds every Zod schema that crosses a process or module boundary, in one folder per backend module. It imports only `zod`. It never imports from `apps/*`.
  - When Go, Rust or Python code reads these payloads, a `generate` task exports JSON Schema to `gen/schema/` and generates `gen/go/` (a Go module in `go.work`), `gen/rust/` (a crate in the Cargo workspace) and `gen/python/` (a uv workspace member). Commit the output.
  - When the main API is not TypeScript, the API code owns the contract instead (see `api-standards`), and `packages/contracts` holds only generated code or does not exist.
- No package imports from `apps/*`.

## Other languages (Go, Rust, Python)

Go modules, Rust crates and Python packages live in `apps/` or `packages/` next to the TS packages. Their libraries come from the `go-stack`, `rust-stack` and `python-stack` skills. Python uses one uv workspace at the root (`[tool.uv.workspace]`, one `uv.lock`), the same way Cargo does. Turborepo sees only pnpm workspace packages, so each one gets a small `package.json` that wraps the toolchain. Do not use Turborepo's experimental `experimentalGoWorkspaces` or `experimentalCargoWorkspaces` flags.

Python scripts: `uv run --package <pkg> pytest`, `uv run ruff check && uv run ruff format --check && uv run ty check`, and the `audit` script from `python-stack`. Python `inputs`: `["src/**", "tests/**", "pyproject.toml", "$TURBO_ROOT$/uv.lock", "$TURBO_ROOT$/pyproject.toml", "$TURBO_ROOT$/.python-version"]`. Put `UV_CACHE_DIR` in `globalPassThroughEnv`.

```
apps/api-go/
  cmd/api/main.go       # wiring: config, pool, handlers, server
  cmd/openapi/main.go   # prints the spec, for the Kubb generate task
  internal/<module>/    # handler.go, service.go, queries.sql, one per business area
  internal/dbq/         # sqlc output
  internal/platform/    # db, http, auth, telemetry
  sqlc.yaml  go.mod  package.json  turbo.json
apps/worker-rs/         Cargo.toml, build.rs, src/, .sqlx/, package.json, turbo.json
go.work                 # with more than one Go module (gen/go counts)
Cargo.toml  Cargo.lock  # [workspace] members, when there are Rust crates
rust-toolchain.toml     # when there are Rust crates
```

```json
{
  "name": "@<project>/api-go",
  "private": true,
  "scripts": {
    "build": "go build -o bin/api ./cmd/api",
    "dev": "go run ./cmd/api",
    "test": "go test -race ./...",
    "lint": "golangci-lint run",
    "audit": "govulncheck ./..."
  },
  "devDependencies": {
    "@<project>/contracts": "workspace:*"
  }
}
```

Rust scripts:

- `build`: `cargo build --release --locked -p <crate>`
- `test`: `cargo nextest run --locked -p <crate>`
- `lint`: `cargo clippy --locked -p <crate> -- -D warnings && cargo deny check licenses bans sources && cargo machete`
- `audit`: `cargo deny check advisories`

Package `turbo.json` (`"extends": ["//"]`). The JS defaults do not fit:

```jsonc
// apps/api-go/turbo.json
{
  "extends": ["//"],
  "tasks": {
    "build": {
      "dependsOn": ["^generate"],
      "inputs": ["**/*.go", "go.mod", "go.sum", "$TURBO_ROOT$/go.work", "$TURBO_ROOT$/go.work.sum"],
      "outputs": ["bin/**"],
      "env": ["GOFLAGS", "CGO_ENABLED", "GOOS", "GOARCH"]
    },
    "test": {
      "dependsOn": ["^generate"],
      "inputs": ["**/*.go", "go.mod", "go.sum", "$TURBO_ROOT$/go.work", "$TURBO_ROOT$/go.work.sum"],
      "env": ["GOFLAGS", "CGO_ENABLED", "DATABASE_URL"]
    }
  }
}

// apps/worker-rs/turbo.json
{
  "extends": ["//"],
  "tasks": {
    "build": {
      "dependsOn": ["^generate"],
      "inputs": [
        "src/**", "build.rs", "Cargo.toml", ".sqlx/**",
        "$TURBO_ROOT$/Cargo.toml", "$TURBO_ROOT$/Cargo.lock", "$TURBO_ROOT$/rust-toolchain.toml"
      ],
      "outputs": ["$TURBO_ROOT$/target/release/<crate>"],
      "env": ["SQLX_OFFLINE", "RUSTFLAGS", "CARGO_PROFILE_*"]
    },
    "test": {
      "dependsOn": ["^generate"],
      "inputs": [
        "src/**", "tests/**", "build.rs", "Cargo.toml", ".sqlx/**",
        "$TURBO_ROOT$/Cargo.toml", "$TURBO_ROOT$/Cargo.lock", "$TURBO_ROOT$/rust-toolchain.toml"
      ],
      "env": ["SQLX_OFFLINE", "RUSTFLAGS", "DATABASE_URL"]
    }
  }
}
```

- Use the same task names as the TS packages (`build`, `dev`, `test`, `lint`), so `turbo run` covers every language. Go, Rust and Python packages also have `audit`. Set `"audit": { "cache": false }` in the root `turbo.json`: the advisory databases change daily, so a cached pass proves nothing.
- Lint config at the root (`.golangci.yml`, `deny.toml`, `rustfmt.toml`, `clippy.toml`, the root `pyproject.toml`) is outside the package. Give `lint` `inputs: ["$TURBO_DEFAULT$", "$TURBO_ROOT$/.golangci.yml"]` and the equivalent per language, so a config change misses the cache.
- List every file that changes the build in `inputs`. Turborepo does not hash `go.sum`, `Cargo.lock` or anything outside the package unless it is listed. A Cargo workspace builds into the root `target/`.
- Env vars: Turborepo 2 runs in strict mode, so a task sees only what `env` and `passThroughEnv` list. Put vars that change the output in `env` (`DATABASE_URL`, `SQLX_OFFLINE`, `GOFLAGS`, `RUSTFLAGS`). Put toolchain paths in the root `globalPassThroughEnv`: `GOPATH`, `GOCACHE`, `GOMODCACHE`, `CARGO_HOME`, `RUSTUP_HOME`.
- Generated contract code (`packages/contracts/gen/go`, `gen/rust`, `gen/python`) sits outside the consuming package. Add `@<project>/contracts` as a `workspace:*` devDependency and `dependsOn: ["^generate"]`, so a contract change misses the cache. A Python consumer also lists it in `[tool.uv.sources]` (see `python-stack`).
- The dependency direction follows the contract owner. TS main: every other package depends on `@<project>/contracts`, as in the `api-go` example. Go, Rust or Python main: `@<project>/contracts` depends on the main backend (its `generate` reads that spec), and the main backend does not depend on contracts. Both directions at once is a cycle, and Turborepo refuses to run.
- Go module names follow the TS backend modules: `internal/orders` matches `modules/orders` and `features/orders`. A small CLI stays a flat `main` package.
- Only the main backend's language runs migrations (see Packages). The others read `packages/db/schema.sql`: sqlc as its `schema:`, sqlx and sqlacodegen against a database loaded from it.
- Express any other dependency between languages the same way, as a `workspace:*` devDependency, so `dependsOn: ["^build"]` orders the tasks (for example, a Go API's spec export runs before the Kubb client is generated).
- Pin the toolchains: `go` and `toolchain` in `go.mod`, and in `go.work` when there is one (it wins), `rust-toolchain.toml` and `.python-version` at the root. CI installs them before `turbo run`.
- Git-ignore `bin/`, `target/`, `.venv/` and `__pycache__/`.
- Exclude `**/gen/**` from Biome (`files.includes` with `!**/gen/**`). Generated JSON Schema and code stay as the generator wrote them.
- Docker: `turbo prune` prunes only the pnpm lockfile. A Go, Rust or Python Dockerfile copies `go.work`, `go.work.sum`, the root `Cargo.toml`, `Cargo.lock`, `rust-toolchain.toml`, the root `pyproject.toml`, `uv.lock` and `.python-version` itself, plus the module or crate and the `gen/` code it uses.
- Biome and the `@/*` alias apply to TS packages only.

## Version pinning

Every dependency is an exact version, and the whole repo uses one version of each. Renovate does the updates.

| Language | One version | Exact pin | Check |
|---|---|---|---|
| TS | pnpm `catalog:` with `catalogMode: strict` in `pnpm-workspace.yaml` | `saveExact: true` in `pnpm-workspace.yaml`. Catalog and `package.json` versions have no `^` or `~` | `syncpack lint` (v15 or newer, it reads catalogs) |
| Go | `go work sync` aligns every module to the workspace build list | `go.mod` versions are exact already | `go work sync && go mod tidy -diff && git diff --exit-code` |
| Rust | `[workspace.dependencies]` in the root `Cargo.toml`. Crates use `dep.workspace = true` | `=1.2.3` | `cargo deny check bans` with `[bans.workspace-dependencies] duplicates = "deny"` and `unused = "deny"`, plus `scripts/check-pins.py` |
| Python | One `uv.lock` resolves the whole workspace | `==1.2.3` | `uv lock --check`, plus `scripts/check-pins.py` |

`.syncpackrc.json`:

```json
{
  "semverGroups": [{ "label": "Exact versions", "range": "", "dependencies": ["**"], "packages": ["**"] }]
}
```

`scripts/check-pins.py`, run with `python3 scripts/check-pins.py`:

```python
#!/usr/bin/env python3
"""Fail when a Cargo.toml or pyproject.toml dependency is not an exact pin."""
import pathlib, re, sys, tomllib

SKIP = {".venv", "target", "node_modules", ".git"}
bad = []
for path in pathlib.Path(".").rglob("*.toml"):
    if path.name not in ("Cargo.toml", "pyproject.toml") or SKIP & set(path.parts):
        continue
    data = tomllib.loads(path.read_text())
    if path.name == "Cargo.toml":
        # shortcut: [target.'cfg(...)'.dependencies] tables are not checked
        tables = [data.get("workspace", {}).get("dependencies", {})]
        tables += [data.get(k, {}) for k in ("dependencies", "dev-dependencies", "build-dependencies")]
        for table in tables:
            for name, spec in table.items():
                if isinstance(spec, dict):
                    if spec.get("workspace") or ("path" in spec and "version" not in spec):
                        continue
                    spec = spec.get("version", "")
                if not spec.startswith("="):
                    bad.append(f"{path}: {name} = {spec!r}")
    else:
        local = set(data.get("tool", {}).get("uv", {}).get("sources", {}))
        deps = list(data.get("project", {}).get("dependencies", []))
        for group in data.get("dependency-groups", {}).values():
            deps += [d for d in group if isinstance(d, str)]
        for dep in deps:
            name = re.split(r"[\s\[<>=!~;@]", dep, maxsplit=1)[0]
            if name not in local and "==" not in dep:
                bad.append(f"{path}: {dep!r}")
print("\n".join(bad))
sys.exit(1 if bad else 0)
```

- Workspace packages stay `workspace:*` (TS), `workspace = true` (Rust) or a `[tool.uv.sources]` workspace entry (Python). They are not pinned.
- lint-staged runs the language's check when a manifest is staged (`package.json`, `pnpm-workspace.yaml`, `go.mod`, `Cargo.toml`, `pyproject.toml`). CI runs them all.

## Files

- kebab-case for every file, including React components (`order-card.tsx`).
- Role suffixes where they help: `.routes.ts`, `.repo.ts`, `.queries.ts`, `.schema.ts`, `.test.ts`.
- Tests sit next to the code they test (`orders.repo.test.ts`). Playwright tests are in `apps/web/e2e/`.
- Import inside a package with `@/` (see `tech-stack`). Import other packages by name, never by relative path.
