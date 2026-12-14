---
name: python-stack
description: Use when starting, scaffolding or adding a dependency to a Python service, worker, script or CLI, or when choosing a Python library. Defines the user's default Python stack (uv workspace, ruff, ty strict, pytest + testcontainers, FastAPI async, Pydantic v2, pydantic-settings, SQLAlchemy 2.0 async on psycopg 3, Alembic when Python is the main backend, OpenTelemetry). Also when the user says "Python stack", "Python service" or "set up a Python app".
---

# Python stack

Defaults for new Python code. In an existing project, follow what the project already uses, even when it differs from this list. The exception is the Required section.

Python is for services and workers where its ecosystem is the reason (ML inference, data and PDF processing, scraping), and for scripts and CLIs. It can also be the main backend. Where the package sits in the monorepo, and how Turborepo runs it, is in `folder-structure`. API conventions in `api-standards` apply unchanged. Look up current docs with `find-docs` before you write setup code. Do not rely on memory for API details.

## Required

These apply in every project, new or existing. When one is missing, add it. When the project uses an alternative (for example black or mypy), keep it and ask before you swap.

- Toolchain pin: `.python-version` at the repo root, matched by `requires-python` in each `pyproject.toml`.
- Version pins: every dependency `==1.2.3` (write it, or `uv add --bounds exact`, a preview flag). Checked by `uv lock --check` and `scripts/check-pins.py` (see `folder-structure`, Version pinning).
- Lint / format: `ruff check` and `ruff format`. Type check: `ty check` with every rule as an error.
- Git hooks: the repo's Husky setup (`tech-stack`), with lint-staged running `ruff format` and `ruff check --fix` on `.py` files, and `pre-push` running the `audit` task.
- Tests: `pytest`.

## Core

| Concern | Choice |
|---------|--------|
| Toolchain | `uv`. Python 3.14 by default. One uv workspace at the repo root, one `uv.lock`, one `.venv`. A workspace has one Python version: when a dependency needs an older one, lower it for the whole workspace, or move that package out as its own uv project with its own lockfile |
| HTTP + OpenAPI | FastAPI, async routes. Code first: the Pydantic models and routes are the spec |
| Data models | Pydantic v2 at every boundary (HTTP, jobs, events, config). Plain dataclasses inside |
| Config / env | `pydantic-settings` (`BaseSettings`). Fail at startup on a missing value |
| Database | SQLAlchemy 2.0 async (`Mapped[...]` models) on psycopg 3 (`postgresql+psycopg://`, `create_async_engine`) |
| Migrations | Alembic, only when Python is the main backend. Otherwise none (see Database) |
| Async | Async-first in services. CPU-bound work goes to `asyncio.to_thread` or a worker. Scripts may stay sync |
| CLI / scripts | `typer` for a CLI with subcommands, `argparse` for a single command. A one-off script is a PEP 723 file run with `uv run --script` |
| Jobs | Per project. When a Python service needs jobs, use `procrastinate` on the same Postgres |
| Tests | `pytest` + `testcontainers[postgres]` (`PostgresContainer`) |
| Lint / format / types | `ruff`, `ty` |
| Vulnerabilities | `pip-audit` on the exported lockfile |

## Layout

```
apps/<name>-py/
  pyproject.toml  package.json  turbo.json
  src/<pkg>/
    main.py         # FastAPI app, wiring
    settings.py     # BaseSettings
    openapi.py      # prints the spec, for the Kubb generate task
    modules/<name>/ # same names as the TS modules
  tests/            # mirrors src/<pkg>/
```

Root `pyproject.toml`:

```toml
[tool.uv.workspace]
members = ["apps/*-py", "packages/contracts/gen/python"]  # plus "packages/db" when Python is the main backend

[tool.ruff.lint]
extend-select = ["E", "F", "I", "UP", "B", "SIM", "S", "ASYNC", "ANN"]

[tool.ruff.lint.per-file-ignores]
"**/tests/**" = ["S101", "ANN"]

[tool.ty.rules]
all = "error"
```

- `ty` has no "disallow untyped defs" switch. Ruff `ANN` closes that gap.
- `ty` finds the venv through `VIRTUAL_ENV`, so run it with `uv run ty check`.
- Ruff and ty config lives only in the root `pyproject.toml`. A package `pyproject.toml` has no `[tool.ruff]` or `[tool.ty]` table: one would replace the root config, not merge with it, and strict mode would silently turn off.
- A package that uses generated contract types declares `contracts` in its dependencies with `[tool.uv.sources] contracts = { workspace = true }`.

## HTTP and the contract

- Every route sets `operation_id` in the `api-standards` form (`listOrders`) and a `response_model`.
- Override the exception handlers so every error, including `RequestValidationError`, is problem+json with the `code` field and `errors[]` from `api-standards`.
- `openapi.py` imports the app and prints `json.dumps(app.openapi())`. It never starts the server. The Turbo `generate` task runs it, then Kubb (see `api-standards` `references/client.md`).
- When Python is the main backend, it owns the contract: job and event payloads are Pydantic models added to the spec components, so every consumer generates from the one spec.
- When the main backend is another language, payload types come from `packages/contracts/gen/python`, generated with `datamodel-code-generator --output-model-type pydantic_v2.BaseModel` (`--input-file-type jsonschema` from `gen/schema` when TS is main, `--input-file-type openapi` from the spec when Go or Rust is main). Do not write a second model by hand.

## Database

The main backend's language owns the migrations, and every other language reads `packages/db/schema.sql` (see `folder-structure`).

- Python is main: `packages/db` is a uv workspace member with the SQLAlchemy models, `alembic.ini` and `migrations/` (`alembic init -t async`). Apps import the models from it. Generate a revision with `alembic revision --autogenerate`, review it, commit it. Never edit an applied revision.
- Python is not main: generate the models with `sqlacodegen` (`declarative` generator) from a database built from `schema.sql`, and commit them. CI regenerates and fails on a diff. Never run Alembic.
- procrastinate's tables come in through the owner's migrations: `procrastinate schema --read` gives the SQL. Never run `procrastinate schema --apply`.

## Telemetry

Same model as `o11y-standards`: one root span per unit of work, fields added to it, no log lines inside a unit of work.

- Set up the OTel SDK in code at startup. Instrument with `opentelemetry-instrumentation-fastapi`, `-httpx` and `-psycopg`.
- Logs: stdlib `logging`, bridged with `opentelemetry-instrumentation-logging` (`LoggingInstrumentor`). The SDK's old `LoggingHandler` is removed. Log only outside a unit of work.
- Export OTLP with `opentelemetry-exporter-otlp`, configured with `OTEL_*` env vars.

## Checks

- The package `lint` script runs `ruff check`, `ruff format --check` and `ty check`.
- Tests: `pytest`.
- The `audit` script: `uv export --package <pkg> --format requirements-txt | uvx pip-audit -r /dev/stdin --no-deps --disable-pip`. pip-audit does not read `uv.lock`. Switch to `uv audit` when it leaves preview.
- CI sets `UV_MALWARE_CHECK=1` and installs with `uv sync --locked`.

## Rules

- Do not add an alternative to a listed choice (for example Poetry, pip-tools, black, flake8, mypy, Django, Flask, Litestar, Celery, SQLModel) unless the user asks.
- Need something not listed? Prefer the standard library or a package the workspace already has. Ask before you add a framework-level dependency.
